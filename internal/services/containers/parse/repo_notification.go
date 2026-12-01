// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package parse

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type RepositoryNotificationAction string

const (
	RepositoryNotificationActionPush   RepositoryNotificationAction = "push"
	RepositoryNotificationActionDelete RepositoryNotificationAction = "delete"
	RepositoryNotificationActionAny    RepositoryNotificationAction = "*"
)

var allowedRepositoryNotificationActions = []RepositoryNotificationAction{
	RepositoryNotificationActionPush,
	RepositoryNotificationActionDelete,
	RepositoryNotificationActionAny,
}

type RepositoryNotification struct {
	Artifact
	Action RepositoryNotificationAction
}

type Artifact struct {
	Name   string
	Tag    string
	Digest string
}

func ParseRepositoryNotification(v string) (*RepositoryNotification, error) {
	idx := strings.LastIndex(v, ":")
	if idx == -1 {
		return nil, errors.New(`no separator ":" found`)
	}
	if idx == len(v)-1 {
		return nil, errors.New(`malformed format: unexpected trailing ":"`)
	}
	artifact, err := parseArtifact(v[:idx])
	if err != nil {
		return nil, fmt.Errorf("parsing artifact `%s`: %w", v[:idx], err)
	}
	action := RepositoryNotificationAction(v[idx+1:])
	isAllowedAction := slices.Contains(allowedRepositoryNotificationActions, action)
	if !isAllowedAction {
		return nil, fmt.Errorf("invalid action `%s` found", action)
	}
	return &RepositoryNotification{
		Artifact: *artifact,
		Action:   action,
	}, nil
}

func parseArtifact(v string) (*Artifact, error) {
	if idx := strings.Index(v, "@"); idx != -1 {
		if idx == len(v)-1 {
			return nil, errors.New(`malformed format: unexpected trailing "@"`)
		}
		return &Artifact{
			Name:   v[:idx],
			Digest: v[idx+1:],
		}, nil
	}
	if idx := strings.Index(v, ":"); idx != -1 {
		if idx == len(v)-1 {
			return nil, errors.New(`malformed format: unexpected trailing ":"`)
		}
		return &Artifact{
			Name: v[:idx],
			Tag:  v[idx+1:],
		}, nil
	}
	return &Artifact{Name: v}, nil
}

func (r RepositoryNotification) String() string {
	return fmt.Sprintf("%s:%s", r.Artifact, r.Action)
}

func (a Artifact) String() string {
	out := a.Name
	if a.Tag != "" {
		out += ":" + a.Tag
	}
	if a.Digest != "" {
		out += "@" + a.Digest
	}
	return out
}
