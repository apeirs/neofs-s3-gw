package main

import (
	"flag"
	"testing"
	"time"

	"github.com/nspcc-dev/neofs-s3-gw/authmate"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

func TestRejectLegacyIssueSecretFlags(t *testing.T) {
	for _, tc := range []struct {
		name     string
		defaults map[string]string
		flags    map[string]string
		want     string
	}{
		{
			name: "no legacy flags",
		},
		{
			name:     "default placement policy is not passed",
			defaults: map[string]string{"container-placement-policy": "REP 2"},
		},
		{
			name:  "one legacy flag",
			flags: map[string]string{"container-id": "container"},
			want:  "--container-id is no longer supported",
		},
		{
			name: "all legacy flags",
			flags: map[string]string{
				"container-id":               "container",
				"container-friendly-name":    "friendly",
				"container-placement-policy": "REP 1",
				"container-policy":           "{}",
			},
			want: "are no longer supported",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := flag.NewFlagSet(t.Name(), flag.ContinueOnError)
			for name, value := range tc.defaults {
				fs.String(name, value, "")
			}
			for name, value := range tc.flags {
				if fs.Lookup(name) == nil {
					fs.String(name, "", "")
				}
				require.NoError(t, fs.Set(name, value))
			}

			err := rejectLegacyIssueSecretFlags(cli.NewContext(nil, fs, nil))
			if tc.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.want)
			require.ErrorContains(t, err, "accessbox.neofs")
		})
	}
}

func TestValidateIssueSecretLifetime(t *testing.T) {
	require.NoError(t, validateIssueSecretLifetime(authmate.MinAccessBoxLifetime))
	require.ErrorContains(t,
		validateIssueSecretLifetime(authmate.MinAccessBoxLifetime-time.Nanosecond),
		"must be at least "+authmate.MinAccessBoxLifetime.String(),
	)
}

func TestIssueSecretContractFlags(t *testing.T) {
	command := issueSecret()
	flags := make(map[string]cli.Flag)
	for _, f := range command.Flags {
		for _, name := range f.Names() {
			flags[name] = f
		}
	}

	rpc, ok := flags["rpc-endpoint"].(*cli.StringFlag)
	require.True(t, ok)
	require.True(t, rpc.Required)

	_, ok = flags["peer"]
	require.False(t, ok)

	_, ok = flags["namespace"]
	require.True(t, ok)

	lifetime, ok := flags["lifetime"].(*cli.DurationFlag)
	require.True(t, ok)
	require.Contains(t, lifetime.Usage, authmate.MinAccessBoxLifetime.String())

	for _, name := range []string{
		"container-id",
		"container-friendly-name",
		"container-placement-policy",
		"container-policy",
	} {
		_, ok = flags[name]
		require.Truef(t, ok, "missing legacy flag %s", name)
	}
}
