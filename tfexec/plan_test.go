// Copyright IBM Corp. 2020, 2026
// SPDX-License-Identifier: MPL-2.0

package tfexec

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-exec/tfexec/internal/testutil"
)

func TestPlanCmd(t *testing.T) {
	td := t.TempDir()

	tf, err := NewTerraform(td, tfVersion(t, testutil.Latest_v1_5))
	if err != nil {
		t.Fatal(err)
	}

	// empty env, to avoid environ mismatch in testing
	tf.SetEnv(map[string]string{})

	t.Run("defaults", func(t *testing.T) {
		planCmd, err := tf.planCmd(context.Background())
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
		}, nil, planCmd)
	})

	t.Run("override all defaults", func(t *testing.T) {
		planCmd, err := tf.planCmd(context.Background(),
			Destroy(true),
			Lock(false),
			LockTimeout("22s"),
			Out("whale"),
			Parallelism(42),
			Refresh(false),
			Replace("ford.prefect"),
			Replace("arthur.dent"),
			State("marvin"),
			Target("zaphod"),
			Target("beeblebrox"),
			Var("android=paranoid"),
			Var("brain_size=planet"),
			VarFile("trillian"),
			Dir("earth"))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=22s",
			"-out=whale",
			"-state=marvin",
			"-var-file=trillian",
			"-lock=false",
			"-parallelism=42",
			"-refresh=false",
			"-replace=ford.prefect",
			"-replace=arthur.dent",
			"-destroy",
			"-target=zaphod",
			"-target=beeblebrox",
			"-var", "android=paranoid",
			"-var", "brain_size=planet",
			"earth",
		}, nil, planCmd)
	})

	t.Run("run a refresh-only plan", func(t *testing.T) {
		planCmd, err := tf.planCmd(context.Background(), RefreshOnly(true))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
			"-refresh-only",
		}, nil, planCmd)
	})

	t.Run("run a generate-config-out plan", func(t *testing.T) {
		planCmd, err := tf.planCmd(context.Background(), GenerateConfigOut("generated.tf"))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-generate-config-out=generated.tf",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
		}, nil, planCmd)
	})
}

func TestPlanJSONCmd(t *testing.T) {
	td := t.TempDir()

	tf, err := NewTerraform(td, tfVersion(t, testutil.Latest_v1_5))
	if err != nil {
		t.Fatal(err)
	}

	// empty env, to avoid environ mismatch in testing
	tf.SetEnv(map[string]string{})

	t.Run("defaults", func(t *testing.T) {
		planCmd, err := tf.planJSONCmd(context.Background())
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
			"-json",
		}, nil, planCmd)
	})

	t.Run("override all defaults", func(t *testing.T) {
		planCmd, err := tf.planJSONCmd(context.Background(),
			Destroy(true),
			Lock(false),
			LockTimeout("22s"),
			Out("whale"),
			Parallelism(42),
			Refresh(false),
			Replace("ford.prefect"),
			Replace("arthur.dent"),
			State("marvin"),
			Target("zaphod"),
			Target("beeblebrox"),
			Var("android=paranoid"),
			Var("brain_size=planet"),
			VarFile("trillian"),
			Dir("earth"))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=22s",
			"-out=whale",
			"-state=marvin",
			"-var-file=trillian",
			"-lock=false",
			"-parallelism=42",
			"-refresh=false",
			"-replace=ford.prefect",
			"-replace=arthur.dent",
			"-destroy",
			"-target=zaphod",
			"-target=beeblebrox",
			"-var", "android=paranoid",
			"-var", "brain_size=planet",
			"-json",
			"earth",
		}, nil, planCmd)
	})

	t.Run("generate-config-out", func(t *testing.T) {
		planCmd, err := tf.planJSONCmd(context.Background(), GenerateConfigOut("generated.tf"))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-generate-config-out=generated.tf",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
			"-json",
		}, nil, planCmd)
	})
}

func TestPlanCmd_AllowDeferral(t *testing.T) {
	td := t.TempDir()

	tf, err := NewTerraform(td, tfVersion(t, testutil.Latest_Alpha_v1_9))
	if err != nil {
		t.Fatal(err)
	}

	// empty env, to avoid environ mismatch in testing
	tf.SetEnv(map[string]string{})

	t.Run("allow deferrals during plan", func(t *testing.T) {
		planCmd, err := tf.planCmd(context.Background(), AllowDeferral(true))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
			"-allow-deferral",
		}, nil, planCmd)
	})
}

func TestPlanCmd_MinimalRefresh(t *testing.T) {
	td := t.TempDir()

	tf, err := NewTerraform(td, tfVersion(t, testutil.Latest_v1_17))
	if err != nil {
		t.Fatal(err)
	}

	// empty env, to avoid environ mismatch in testing
	tf.SetEnv(map[string]string{})

	t.Run("minimal-refresh plan", func(t *testing.T) {
		planCmd, err := tf.planCmd(context.Background(), MinimalRefresh(true))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
			"-minimal-refresh",
		}, nil, planCmd)
	})

	t.Run("minimal-refresh destroy plan", func(t *testing.T) {
		planCmd, err := tf.planCmd(context.Background(), Destroy(true), MinimalRefresh(true))
		if err != nil {
			t.Fatal(err)
		}

		assertCmd(t, []string{
			"plan",
			"-no-color",
			"-input=false",
			"-detailed-exitcode",
			"-lock-timeout=0s",
			"-lock=true",
			"-parallelism=10",
			"-refresh=true",
			"-destroy",
			"-minimal-refresh",
		}, nil, planCmd)
	})

	t.Run("minimal-refresh unsupported version", func(t *testing.T) {
		tf, err := NewTerraform(td, tfVersion(t, testutil.Latest_v1_16))
		if err != nil {
			t.Fatal(err)
		}

		_, err = tf.planCmd(context.Background(), MinimalRefresh(true))
		if err == nil {
			t.Fatal("expected an error but received none")
		}

		expectedErr := "minimal-refresh option was introduced in Terraform 1.17.0"
		if !strings.Contains(err.Error(), expectedErr) {
			t.Fatalf("expected error to contain %q, got: %q", expectedErr, err)
		}
	})

	t.Run("minimal-refresh and refresh=false returns an error", func(t *testing.T) {
		_, err := tf.planCmd(context.Background(), Refresh(false), MinimalRefresh(true))
		if err == nil {
			t.Fatal("expected an error but received none")
		}

		expectedErr := "cannot use refresh=false with minimal-refresh"
		if !strings.Contains(err.Error(), expectedErr) {
			t.Fatalf("expected error to contain %q, got: %q", expectedErr, err)
		}
	})

	t.Run("minimal-refresh and refresh-only returns an error", func(t *testing.T) {
		_, err := tf.planCmd(context.Background(), RefreshOnly(true), MinimalRefresh(true))
		if err == nil {
			t.Fatal("expected an error but received none")
		}

		expectedErr := "cannot use refresh-only with minimal-refresh"
		if !strings.Contains(err.Error(), expectedErr) {
			t.Fatalf("expected error to contain %q, got: %q", expectedErr, err)
		}
	})
}

func TestJSONCommandStdout(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		run  func(*Terraform, context.Context, io.Writer) error
	}{
		{"PlanJSON", func(tf *Terraform, ctx context.Context, w io.Writer) error {
			_, err := tf.PlanJSON(ctx, w)
			return err
		}},
		{"ApplyJSON", func(tf *Terraform, ctx context.Context, w io.Writer) error { return tf.ApplyJSON(ctx, w) }},
		{"DestroyJSON", func(tf *Terraform, ctx context.Context, w io.Writer) error { return tf.DestroyJSON(ctx, w) }},
		{"RefreshJSON", func(tf *Terraform, ctx context.Context, w io.Writer) error { return tf.RefreshJSON(ctx, w) }},
		{"InitJSON", func(tf *Terraform, ctx context.Context, w io.Writer) error { return tf.InitJSON(ctx, w) }},
		{"Test", func(tf *Terraform, ctx context.Context, w io.Writer) error { return tf.Test(ctx, w) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			tf, err := NewTerraform(t.TempDir(), executable)
			if err != nil {
				t.Fatal(err)
			}
			tf.SetEnv(map[string]string{"TFEXEC_TEST_JSON_COMMAND_STDOUT": "1"})
			if _, _, err := tf.Version(ctx, false); err != nil {
				t.Fatal(err)
			}

			var configured, output bytes.Buffer
			tf.SetStdout(&configured)
			if err := tt.run(tf, ctx, &output); err != nil {
				t.Fatal(err)
			}
			if workspace, err := tf.WorkspaceShow(ctx); err != nil || workspace != "default" {
				t.Fatalf("WorkspaceShow() = %q, %v; want default, nil", workspace, err)
			}
			if got, want := output.String(), `{"type":"log"}`+"\n"; got != want {
				t.Errorf("command stdout = %q; want %q", got, want)
			}
			if got, want := configured.String(), "default\n"; got != want {
				t.Errorf("configured stdout = %q; want %q", got, want)
			}
		})
	}
}

func runJSONCommandStdoutMock() {
	switch os.Args[1] {
	case "version":
		fmt.Println(`{"terraform_version":"1.9.0"}`)
	case "plan", "apply", "destroy", "refresh", "init", "test":
		fmt.Println(`{"type":"log"}`)
	case "workspace":
		fmt.Println("default")
	default:
		fmt.Fprintln(os.Stderr, "unexpected Terraform command:", os.Args[1:])
		os.Exit(1)
	}
}
