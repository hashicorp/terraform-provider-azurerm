// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package validate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/hashicorp/go-azure-sdk/resource-manager/oracledatabase/2025-09-01/autonomousdatabases"
	"github.com/hashicorp/terraform-provider-azurerm/internal/tf/validation"
)

func AutonomousDatabaseName(i any, k string) ([]string, []error) {
	return validation.All(
		validation.StringMatch(regexp.MustCompile(`^\p{L}`), "must start with a letter"),
		validation.StringMatch(regexp.MustCompile(`^[\p{L}\p{N}]*$`), "must contain only letters and numbers"),
		validation.StringLenBetween(0, 30),
	)(i, k)
}

// AutonomousDatabasePassword checks the password rules one at a time and never puts the value
// itself in an error, since validation errors end up in logs.
func AutonomousDatabasePassword(i any, k string) ([]string, []error) {
	v, ok := i.(string)
	if !ok {
		return nil, []error{fmt.Errorf("expected type of %q to be string", k)}
	}

	rules := []struct {
		ok  bool
		msg string
	}{
		{len(v) >= 12 && len(v) <= 30, "must be 12 to 30 characters"},
		{!strings.Contains(v, `"`), `must not contain the double quote (") character`},
		{strings.ContainsFunc(v, unicode.IsUpper), "must contain at least one uppercase letter"},
		{strings.ContainsFunc(v, unicode.IsLower), "must contain at least one lowercase letter"},
		{strings.ContainsFunc(v, unicode.IsNumber), "must contain at least one number"},
		{!strings.Contains(v, "admin"), `must not contain the username "admin"`},
	}
	for _, r := range rules {
		if !r.ok {
			return nil, []error{fmt.Errorf("%q %s", k, r.msg)}
		}
	}

	return nil, nil
}

func AdbsComputeModel(i any, k string) (warnings []string, errors []error) {
	v, ok := i.(string)
	if !ok {
		return []string{}, append(errors, fmt.Errorf("expected type of %s to be string", k))
	}

	if v != string(autonomousdatabases.ComputeModelECPU) && v != string(autonomousdatabases.ComputeModelOCPU) {
		return []string{}, append(errors, fmt.Errorf("%v must be %v or %v", k, string(autonomousdatabases.ComputeModelECPU), string(autonomousdatabases.ComputeModelOCPU)))
	}

	return []string{}, []error{}
}

func AutonomousDatabaseCharacterSet(i any, k string) ([]string, []error) {
	return validation.StringInSlice([]string{
		"AL32UTF8",
		"AR8ADOS710",
		"AR8ADOS720",
		"AR8APTEC715",
		"AR8ARABICMACS",
		"AR8ASMO8X",
		"AR8ISO8859P6",
		"AR8MSWIN1256",
		"AR8MUSSAD768",
		"AR8NAFITHA711",
		"AR8NAFITHA721",
		"AR8SAKHR706",
		"AR8SAKHR707",
		"AZ8ISO8859P9E",
		"BG8MSWIN",
		"BG8PC437S",
		"BLT8CP921",
		"BLT8ISO8859P13",
		"BLT8MSWIN1257",
		"BLT8PC775",
		"BN8BSCII",
		"CDN8PC863",
		"CEL8ISO8859P14",
		"CL8ISO8859P5",
		"CL8ISOIR111",
		"CL8KOI8R",
		"CL8KOI8U",
		"CL8MACCYRILLICS",
		"CL8MSWIN1251",
		"EE8ISO8859P2",
		"EE8MACCES",
		"EE8MACCROATIANS",
		"EE8MSWIN1250",
		"EE8PC852",
		"EL8DEC",
		"EL8ISO8859P7",
		"EL8MACGREEKS",
		"EL8MSWIN1253",
		"EL8PC437S",
		"EL8PC851",
		"EL8PC869",
		"ET8MSWIN923",
		"HU8ABMOD",
		"HU8CWI2",
		"IN8ISCII",
		"IS8PC861",
		"IW8ISO8859P8",
		"IW8MACHEBREWS",
		"IW8MSWIN1255",
		"IW8PC1507",
		"JA16EUC",
		"JA16EUCTILDE",
		"JA16SJIS",
		"JA16SJISTILDE",
		"JA16VMS",
		"KO16KSC5601",
		"KO16KSCCS",
		"KO16MSWIN949",
		"LA8ISO6937",
		"LA8PASSPORT",
		"LT8MSWIN921",
		"LT8PC772",
		"LT8PC774",
		"LV8PC1117",
		"LV8PC8LR",
		"LV8RST104090",
		"N8PC865",
		"NE8ISO8859P10",
		"NEE8ISO8859P4",
		"RU8BESTA",
		"RU8PC855",
		"RU8PC866",
		"SE8ISO8859P3",
		"TH8MACTHAIS",
		"TH8TISASCII",
		"TR8DEC",
		"TR8MACTURKISHS",
		"TR8MSWIN1254",
		"TR8PC857",
		"US7ASCII",
		"US8PC437",
		"UTF8",
		"VN8MSWIN1258",
		"VN8VN3",
		"WE8DEC",
		"WE8DG",
		"WE8ISO8859P1",
		"WE8ISO8859P15",
		"WE8ISO8859P9",
		"WE8MACROMAN8S",
		"WE8MSWIN1252",
		"WE8NCR4970",
		"WE8NEXTSTEP",
		"WE8PC850",
		"WE8PC858",
		"WE8PC860",
		"WE8ROMAN8",
		"ZHS16CGB231280",
		"ZHS16GBK",
		"ZHT16BIG5",
		"ZHT16CCDC",
		"ZHT16DBT",
		"ZHT16HKSCS",
		"ZHT16MSWIN950",
		"ZHT32EUC",
		"ZHT32SOPS",
		"ZHT32TRIS",
	}, false)(i, k)
}

func AutonomousDatabaseNationalCharacterSet(i any, k string) ([]string, []error) {
	return validation.StringInSlice([]string{
		"AL16UTF16",
		"UTF8",
	}, false)(i, k)
}
