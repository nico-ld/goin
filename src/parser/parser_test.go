package parser

import (
	"errors"
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	p := Parser{IsAlias: func(a string) bool { return a == "-work" }}

	tests := []struct {
		name     string
		args     []string
		want     Request
		wantCode int // 0 = no error expected
	}{
		{"directory", []string{"proj"}, Request{Command: CmdGo, Args: []string{"proj"}}, 0},
		{"create", []string{"-p", "proj"}, Request{Command: CmdGo, Args: []string{"proj"}, Options: Options{Create: true}}, 0},
		{"combined", []string{"-pa", "proj"}, Request{Command: CmdGo, Args: []string{"proj"}, Options: Options{Create: true, Hidden: true}}, 0},
		{"separate", []string{"-p", "-a", "proj"}, Request{Command: CmdGo, Args: []string{"proj"}, Options: Options{Create: true, Hidden: true}}, 0},
		{"extra ignored", []string{"proj", "other"}, Request{Command: CmdGo, Args: []string{"proj"}}, 0},
		{"help", []string{"-h"}, Request{Command: CmdHelp}, 0},
		{"alias", []string{"-work"}, Request{Command: CmdAlias, Args: []string{"-work"}}, 0},
		{"version", []string{"--version"}, Request{Command: CmdVersion}, 0},
		{"set-alias", []string{"--set-alias", "a", "~/b"}, Request{Command: CmdSetAlias, Args: []string{"a", "~/b"}}, 0},

		{"no args", nil, Request{}, 3},
		{"unknown short", []string{"-x", "proj"}, Request{}, 1},
		{"unknown long", []string{"--nope"}, Request{}, 1},
		{"long not first", []string{"-p", "--version"}, Request{}, 1},
		{"set-alias missing", []string{"--set-alias", "a"}, Request{}, 1},
		{"unset-alias missing", []string{"--unset-alias"}, Request{}, 1},
		{"only modifier", []string{"-p"}, Request{}, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := p.Parse(tt.args)
			if tt.wantCode != 0 {
				var ue *UsageError
				if !errors.As(err, &ue) || ue.Code != tt.wantCode {
					t.Fatalf("want UsageError code %d, got %v", tt.wantCode, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}