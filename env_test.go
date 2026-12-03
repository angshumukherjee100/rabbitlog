package rabbitlog_test

import (
	"reflect"
	"testing"

	"github.com/angshumukherjee100/rabbitlog"
)

func TestConfigFromEnv(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want rabbitlog.Config
	}{
		{
			name: "nothing set leaves config empty",
			env:  map[string]string{},
			want: rabbitlog.Config{},
		},
		{
			name: "all variables set",
			env: map[string]string{
				rabbitlog.EnvLevel:  "debug",
				rabbitlog.EnvFormat: "console",
				rabbitlog.EnvOutput: "stdout",
			},
			want: rabbitlog.Config{Level: "debug", Format: "console", Output: "stdout"},
		},
		{
			name: "partial",
			env:  map[string]string{rabbitlog.EnvLevel: "warn"},
			want: rabbitlog.Config{Level: "warn"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Start from a clean slate so the host environment can't leak in.
			for _, k := range []string{rabbitlog.EnvLevel, rabbitlog.EnvFormat, rabbitlog.EnvOutput} {
				t.Setenv(k, "")
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			// Config holds a map, so it is not comparable with ==.
			if got := rabbitlog.ConfigFromEnv(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ConfigFromEnv() = %+v; want %+v", got, tt.want)
			}
		})
	}
}
