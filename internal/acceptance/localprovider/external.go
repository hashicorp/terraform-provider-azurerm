// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

//go:build externalprovider

package localprovider

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// BinaryEnvVar names a provider that has already been built with `go build ./internal/tools/acctest-provider`, which saves each test from checking
// it is up to date. Without it the first test to run builds it.
const BinaryEnvVar = "TF_ACC_PROVIDER_BINARY"

const (
	module   = "github.com/hashicorp/terraform-provider-azurerm"
	registry = "registry.terraform.io/hashicorp/"
)

// names are what a test config can call the provider built from this code: its own name, and a second for a config that needs two of them.
var names = []string{"azurerm", "azurerm-alt"}

var (
	setUpOnce sync.Once
	setUpErr  error
	binary    string
)

// Providers returns what points a test at the provider built from this code under each of the names given: here, where Terraform can find it as
// its own program.
func Providers(_ string, wanted ...string) (map[string]func() (tfprotov5.ProviderServer, error), map[string]resource.ExternalProvider, error) {
	setUpOnce.Do(func() {
		setUpErr = setUp()
	})

	if setUpErr != nil {
		return nil, nil, fmt.Errorf("setting up the provider as its own program: %+v", setUpErr)
	}

	external := make(map[string]resource.ExternalProvider, len(wanted))
	for _, name := range wanted {
		external[name] = resource.ExternalProvider{
			Source:            registry + name,
			VersionConstraint: "=" + Version,
		}
	}

	return nil, external, nil
}

// ReadSchema returns the schema of the provider built from this code, as far as which arguments and blocks it has.
func ReadSchema(ctx context.Context, _ string) (*tfprotov5.GetProviderSchemaResponse, error) {
	if _, _, err := Providers(""); err != nil {
		return nil, err
	}

	output, err := exec.CommandContext(ctx, binary, "-schema").Output()
	if err != nil {
		return nil, fmt.Errorf("asking the provider for its schema: %+v", err)
	}

	var summary schemaSummary
	if err := json.Unmarshal(output, &summary); err != nil {
		return nil, fmt.Errorf("reading the provider's schema: %+v", err)
	}

	schema := &tfprotov5.GetProviderSchemaResponse{
		Provider:          &tfprotov5.Schema{Block: expand(summary.Provider)},
		ResourceSchemas:   make(map[string]*tfprotov5.Schema, len(summary.Resources)),
		DataSourceSchemas: make(map[string]*tfprotov5.Schema, len(summary.DataSources)),
	}

	for name, block := range summary.Resources {
		schema.ResourceSchemas[name] = &tfprotov5.Schema{Block: expand(block)}
	}

	for name, block := range summary.DataSources {
		schema.DataSourceSchemas[name] = &tfprotov5.Schema{Block: expand(block)}
	}

	return schema, nil
}

func expand(block schemaBlock) *tfprotov5.SchemaBlock {
	result := &tfprotov5.SchemaBlock{}

	for _, name := range block.Arguments {
		result.Attributes = append(result.Attributes, &tfprotov5.SchemaAttribute{Name: name, Optional: true})
	}

	for name, nested := range block.Blocks {
		result.BlockTypes = append(result.BlockTypes, &tfprotov5.SchemaNestedBlock{TypeName: name, Block: expand(nested)})
	}

	return result
}

// setUp builds the provider if it has to, lays it out where Terraform looks for providers, and tells Terraform to look there.
func setUp() error {
	if os.Getenv("TC_TEST_VIA_VCR") != "" {
		return errors.New("a test recording with VCR needs the provider inside the test, so build it without the `externalprovider` tag")
	}

	binary = os.Getenv(BinaryEnvVar)

	source := binary
	if binary == "" {
		root, err := repositoryRoot()
		if err != nil {
			return err
		}

		source = root
	}

	cache, err := os.UserCacheDir()
	if err != nil {
		return fmt.Errorf("finding somewhere to keep the provider: %+v", err)
	}

	// one folder per checkout, or per provider handed in, so two of them never share a provider
	dir := filepath.Join(cache, "terraform-provider-azurerm-acctest", fmt.Sprintf("%x", sha256.Sum256([]byte(source)))[:16])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	if binary == "" {
		binary = filepath.Join(dir, "terraform-provider-azurerm"+executableSuffix())

		if err := build(source, dir, binary); err != nil {
			return err
		}
	}

	if binary, err = filepath.Abs(binary); err != nil {
		return err
	}

	if _, err := os.Stat(binary); err != nil {
		return fmt.Errorf("finding the provider: %+v", err)
	}

	mirror := filepath.Join(dir, "mirror")
	for _, name := range names {
		target := filepath.Join(mirror, filepath.FromSlash(registry+name), Version, runtime.GOOS+"_"+runtime.GOARCH, fmt.Sprintf("terraform-provider-%s_v%s%s", name, Version, executableSuffix()))

		if err := link(binary, target); err != nil {
			return fmt.Errorf("laying out the provider for Terraform: %+v", err)
		}
	}

	config, err := cliConfig(mirror)
	if err != nil {
		return err
	}

	configPath := filepath.Join(dir, "terraform.rc")
	if err := writeFile(configPath, config); err != nil {
		return err
	}

	return os.Setenv("TF_CLI_CONFIG_FILE", configPath)
}

// repositoryRoot finds this checkout from the folder the test is run in, which `go test` makes the folder of the package under test.
func repositoryRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		contents, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.HasPrefix(string(contents), "module "+module+"\n") {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("the tests are not being run from a checkout of the provider, so it cannot be built: build it and set `%s`", BinaryEnvVar)
		}

		dir = parent
	}
}

// build builds the provider, which is quick when it is already up to date. Tests of several packages run at once, so they take turns, and the
// provider they share is only replaced when it has changed, and then in one step, as another test may be running it.
func build(root, dir, output string) error {
	lock := filepath.Join(dir, "build.lock")

	for {
		err := os.Mkdir(lock, 0o755)
		if err == nil {
			break
		}

		if !os.IsExist(err) {
			return err
		}

		// a lock this old was left behind by a run that was killed
		if info, err := os.Stat(lock); err == nil && time.Since(info.ModTime()) > 20*time.Minute {
			_ = os.Remove(lock)
			continue
		}

		time.Sleep(500 * time.Millisecond)
	}

	defer os.Remove(lock)

	var stderr bytes.Buffer

	built := output + ".built"

	cmd := exec.Command("go", "build", "-ldflags=-s -w -X="+module+"/version.ProviderVersion=acc", "-o", built, "./internal/tools/acctest-provider")
	cmd.Dir = root
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("building the provider: %+v\n%s", err, stderr.String())
	}

	want, err := checksum(built)
	if err != nil {
		return err
	}

	if have, err := checksum(output); err == nil && have == want {
		return nil
	}

	temp := fmt.Sprintf("%s.%d", output, os.Getpid())
	defer os.Remove(temp)

	if err := copyFile(built, temp); err != nil {
		return err
	}

	return os.Rename(temp, output)
}

func checksum(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func copyFile(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()

	target, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}

	if _, err := io.Copy(target, source); err != nil {
		target.Close()
		return err
	}

	return target.Close()
}

// link makes target the provider. Another test may be doing the same at the same moment, so it is made to one side and moved into place.
func link(binary, target string) error {
	if existing, err := os.Readlink(target); err == nil && existing == binary {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}

	temp := fmt.Sprintf("%s.%d", target, os.Getpid())
	_ = os.Remove(temp)

	if err := os.Symlink(binary, temp); err != nil {
		// not every system allows links, and a second name for the same file does as well
		if err := os.Link(binary, temp); err != nil {
			return err
		}
	}

	return os.Rename(temp, target)
}

// cliConfig returns the Terraform CLI config that has the provider built from this code found on disk and every other provider, and every release
// of this one, found as usual. It carries over the config already in use, as setting a config file replaces that one.
func cliConfig(mirror string) (string, error) {
	existing := ""

	path := os.Getenv("TF_CLI_CONFIG_FILE")
	if path == "" {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, ".terraformrc")
		}
	}

	if contents, err := os.ReadFile(path); err == nil {
		existing = string(contents)
	}

	if strings.Contains(existing, "provider_installation") {
		return "", fmt.Errorf("the Terraform CLI config at %s already says where providers come from, which the tests need to set themselves: remove its `provider_installation` block, or build the tests without the `externalprovider` tag", path)
	}

	included := make([]string, 0, len(names))
	for _, name := range names {
		included = append(included, fmt.Sprintf("%q", registry+name))
	}

	// a name that only exists for the tests is kept from the registry, which has never heard of it
	return fmt.Sprintf("%s\nprovider_installation {\n  filesystem_mirror {\n    path    = %q\n    include = [%s]\n  }\n  direct {\n    exclude = [%q]\n  }\n}\n", existing, filepath.ToSlash(mirror), strings.Join(included, ", "), registry+"azurerm-alt"), nil
}

func writeFile(path, contents string) error {
	temp := fmt.Sprintf("%s.%d", path, os.Getpid())
	if err := os.WriteFile(temp, []byte(contents), 0o644); err != nil {
		return err
	}

	return os.Rename(temp, path)
}

func executableSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}

	return ""
}
