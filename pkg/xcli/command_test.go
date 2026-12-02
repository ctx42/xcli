// SPDX-FileCopyrightText: (c) 2026 Rafal Zajac
// SPDX-License-Identifier: MIT

package xcli_test

import (
	"context"
	"flag"
	"testing"

	"github.com/ctx42/ring/pkg/ring/ringtest"
	"github.com/ctx42/testing/pkg/assert"
	"github.com/ctx42/xflag/pkg/xflag"
	"github.com/ctx42/xrr/pkg/xrr/xrrtest"

	"github.com/ctx42/xcli/pkg/xcli/internal/fixture"
	"github.com/ctx42/xcli/pkg/xcli/xclitest"

	. "github.com/ctx42/xcli/pkg/xcli"
)

func Test_WithFlags(t *testing.T) {
	// --- Given ---
	fs := xflag.NewFlagSet("name", flag.ContinueOnError)
	cmd := &Command{}

	// --- When ---
	WithFlags(fs)(cmd)

	// --- Then ---
	assert.Equal(t, "name", cmd.Name())
}

func Test_NewCommand(t *testing.T) {
	t.Run("with Function", func(t *testing.T) {
		// --- Given ---
		tst := xclitest.New(t).WetStdout()

		// --- When ---
		cmd := NewCommand("root", tst.Func())

		// --- Then ---
		assert.NoError(t, cmd.Parse())

		assert.NoError(t, cmd.Run(t.Context(), tst.Ring()))
		assert.Equal(t, "command `root` with args []", tst.Stdout())
	})

	t.Run("command without function", func(t *testing.T) {
		// --- Given ---
		tst := xclitest.New(t)

		// --- When ---
		cmd := NewCommand("root", nil)

		// --- Then ---
		assert.NoError(t, cmd.Parse())

		err := cmd.Run(t.Context(), tst.Ring())
		assert.ErrorIs(t, ErrNoDefault, err)
		xrrtest.AssertEqual(t, "default command not defined for `root`", err)
	})

	t.Run("command requires subcommand to be defined", func(t *testing.T) {
		// --- Given ---
		tst := xclitest.New(t)

		// --- When ---
		root := NewCommand("root", nil)
		root.Add(NewCommand("sub", xclitest.NopFunc))

		// --- Then ---
		assert.NoError(t, root.Parse())

		err := root.Run(t.Context(), tst.Ring())
		assert.ErrorIs(t, ErrSubCmdReq, err)
		xrrtest.AssertEqual(t, "subcommand required for `root`", err)
	})

	t.Run("command name overrides flag set name", func(t *testing.T) {
		// --- Given ---
		fs := xflag.NewFlagSet("name", flag.ContinueOnError)

		// --- When ---
		cmd := NewCommand("root", nil, WithFlags(fs))

		// --- Then ---
		assert.Equal(t, "root", cmd.Name())
	})
}

func Test_Command_Name(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("root", nil)

	// --- When ---
	have := cmd.Name()

	// --- Then ---
	assert.Equal(t, "root", have)
}

func Test_Command_Flags(t *testing.T) {
	// --- Given ---
	fs := xflag.NewFlagSet("name", flag.ContinueOnError)
	cmd := NewCommand("root", nil, WithFlags(fs))

	// --- When ---
	have := cmd.Flags()

	// --- Then ---
	assert.Same(t, fs, have)
}

func Test_Command_MetaLookup(t *testing.T) {
	t.Run("existing", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("root", nil).MetaSet("key", 1)

		// --- When ---
		have, ok := cmd.MetaLookup("key")

		// --- Then ---
		assert.True(t, ok)
		assert.Equal(t, 1, have)
	})

	t.Run("not existing", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("root", nil)

		// --- When ---
		have, ok := cmd.MetaLookup("key")

		// --- Then ---
		assert.False(t, ok)
		assert.Nil(t, have)
	})
}

func Test_Command_MetaGet(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("root", nil).MetaSet("key", 1)

	// --- When ---
	have := cmd.MetaGet("key")

	// --- Then ---
	assert.Equal(t, 1, have)
}

func Test_Command_MetaSet(t *testing.T) {
	// --- Given ---
	sub := NewCommand("sub", nil)
	root := NewCommand("root", nil).Add(sub)

	// --- When ---
	have := sub.MetaSet("key", 1)

	// --- Then ---
	assert.Same(t, sub, have)
	assert.Equal(t, map[string]any{"key": 1}, root.MetaAll())
}

func Test_Command_MetaDelete(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("root", nil).MetaSet("key", 1).MetaSet("other", 2)

	// --- When ---
	cmd.MetaDelete("key")

	// --- Then ---
	assert.Equal(t, map[string]any{"other": 2}, cmd.MetaAll())
}

func Test_Command_MetaAll(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("root", nil).MetaSet("key", 1)

	// --- When ---
	have := cmd.MetaAll()

	// --- Then ---
	assert.Equal(t, map[string]any{"key": 1}, have)
}

func Test_Command_Add(t *testing.T) {
	t.Run("add multiple", func(t *testing.T) {
		// --- Given ---
		root := NewCommand("root", nil)
		sa := NewCommand("sub-a", nil)
		sba := NewCommand("sub-b-a", nil)
		sb := NewCommand("sub-b", nil).Add(sba)

		// --- When ---
		have := root.Add(sa, sb)

		// --- Then ---
		assert.Same(t, root, have)
		want := "" +
			"cmd: root\n" +
			"  cmd: sub-a\n" +
			"  cmd: sub-b\n" +
			"    cmd: sub-b-a\n"
		assert.Equal(t, want, have.Describe())
		assert.Same(t, root.MetaAll(), sa.MetaAll())
		assert.Same(t, root.MetaAll(), sb.MetaAll())
		assert.Same(t, root.MetaAll(), sba.MetaAll())
	})

	t.Run("share metadata at every depth", func(t *testing.T) {
		// --- Given ---
		root := NewCommand("root", nil)
		sbaa := NewCommand("sub-b-a-a", nil)
		sba := NewCommand("sub-b-a", nil).Add(sbaa)
		sb := NewCommand("sub-b", nil).Add(sba)

		// --- When ---
		root.Add(sb)

		// --- Then ---
		assert.Same(t, root.MetaAll(), sb.MetaAll())
		assert.Same(t, root.MetaAll(), sba.MetaAll())
		assert.Same(t, root.MetaAll(), sbaa.MetaAll())
	})

	t.Run("keep subcommand metadata", func(t *testing.T) {
		// --- Given ---
		root := NewCommand("root", nil).MetaSet("shared", "root")
		sbaa := NewCommand("sub-b-a-a", nil).MetaSet("deep", 3)
		sba := NewCommand("sub-b-a", nil).Add(sbaa)
		sb := NewCommand("sub-b", nil).
			MetaSet("sub", 1).
			MetaSet("shared", "sub").
			Add(sba)

		// --- When ---
		root.Add(sb)

		// --- Then ---
		want := map[string]any{"shared": "root", "sub": 1, "deep": 3}
		assert.Equal(t, want, root.MetaAll())
		assert.Same(t, root.MetaAll(), sbaa.MetaAll())
	})
}

func Test_Command_UsageFlagName(t *testing.T) {
	t.Run("add bool", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("root", nil)
		cmd.Flags().Bool("help", false, "show help")

		// --- When ---
		have := cmd.UsageFlagName("help")

		// --- Then ---
		assert.Same(t, cmd, have)
		assert.NoError(t, cmd.Parse("--help"))
		assert.True(t, cmd.Flags().GetBool("help"))
	})
}

func Test_Command_ShouldRunUsage(t *testing.T) {
	t.Run("true", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("root", nil).UsageFlagName("help")
		cmd.Flags().Bool("help", false, "show help")
		assert.NoError(t, cmd.Parse("--help"))

		// --- When ---
		have := cmd.ShouldRunUsage()

		// --- Then ---
		assert.True(t, have)
	})

	t.Run("false", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("root", nil).UsageFlagName("help")
		cmd.Flags().Bool("help", false, "show help")

		// --- When ---
		have := cmd.ShouldRunUsage()

		// --- Then ---
		assert.False(t, have)
	})

	t.Run("always true", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("root", nil).UsageFlagName("help")
		cmd.Flags().Bool("help", true, "show help")

		// --- When ---
		have := cmd.ShouldRunUsage()

		// --- Then ---
		assert.True(t, have)
	})

	t.Run("true when help flag not defined", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("root", nil)
		assert.NoError(t, cmd.Parse("-h"))

		// --- When ---
		have := cmd.ShouldRunUsage()

		// --- Then ---
		assert.True(t, have)
	})

	t.Run("true when parent command help requested", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()

		sub := NewCommand("sub", xclitest.DbgFunc).
			UsageFlagName("help")
		sub.Flags().Bool("help", false, "sub-desc")

		root := NewCommand("root", nil).
			UsageFlagName("help").
			Add(sub)
		root.Flags().Bool("help", false, "root-desc")
		assert.NoError(t, root.Parse("--help", "sub"))

		// --- When ---
		have := root.ShouldRunUsage()

		// --- Then ---
		assert.True(t, have)

		assert.NoError(t, root.Run(t.Context(), tst.Ring()))
		want := "" +
			"Usage of `root sub`:\n" +
			"\n" +
			"OPTIONS:\n" +
			"      --help    sub-desc\n"
		assert.Equal(t, want, tst.Stdout())
		assert.Empty(t, root.Args())
	})
}

func Test_Command_ShortDesc(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("cmd", nil)

	// --- When ---
	have := cmd.ShortDesc("short desc")

	// --- Then ---
	assert.Same(t, cmd, have)

	assert.Equal(t, "Usage of `cmd`:\n\n  short desc\n", cmd.Help())
}

func Test_Command_LongDesc(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("cmd", nil)

	// --- When ---
	have := cmd.LongDesc("long desc")

	// --- Then ---
	assert.Same(t, cmd, have)

	assert.Equal(t, "Usage of `cmd`:\n\n  long desc\n", cmd.Help())
}

func Test_Command_Example(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("cmd", nil).Example("cmd a", "first")

	// --- When ---
	have := cmd.Example("cmd b", "second")

	// --- Then ---
	assert.Same(t, cmd, have)

	want := "" +
		"Usage of `cmd`:\n\n" +
		"EXAMPLES:\n" +
		"  cmd a    # first\n" +
		"  cmd b    # second\n"
	assert.Equal(t, want, cmd.Help())
}

func Test_Command_ArgsRule(t *testing.T) {
	t.Run("set", func(t *testing.T) {
		// --- Given ---
		tst := xclitest.New(t)
		cmd := tst.Cmd("root", xclitest.NopFunc, "arg0", "arg1")
		cmd.ArgsRule(MinArgsRule(3))

		// --- When ---
		err := cmd.Run(t.Context(), tst.Ring())

		// --- Then ---
		want := "" +
			"command `root`: wrong number of arguments: " +
			"want at least 3, got 2"
		assert.ErrorEqual(t, want, err)
		assert.ErrorIs(t, ErrArgCount, err)
		assert.Equal(t, []string{"arg0", "arg1"}, cmd.Args())
	})

	t.Run("nil sets the default", func(t *testing.T) {
		// --- Given ---
		tst := xclitest.New(t)
		cmd := tst.Cmd("root", xclitest.NopFunc, "arg0")
		cmd.ArgsRule(nil)

		// --- When ---
		err := cmd.Run(t.Context(), tst.Ring())

		// --- Then ---
		want := "command `root`: wrong number of arguments: want none, got 1"
		assert.ErrorEqual(t, want, err)
		assert.ErrorIs(t, ErrArgCount, err)
	})
}

func Test_Command_Args(t *testing.T) {
	// --- Given ---
	cmd := NewCommand("cmd", nil).ArgsRule(MinArgsRule(0))
	cmd.Flags().Bool("flag", false, "usage")
	assert.NoError(t, cmd.Parse("--flag", "arg0", "arg1"))

	// --- When ---
	have := cmd.Args()

	// --- Then ---
	assert.Equal(t, []string{"arg0", "arg1"}, have)
}

func Test_Command_Execute(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := fixture.TstCmd()

		// --- When ---
		err := root.Execute(t.Context(), tst.Ring("sub-b", "arg0", "arg1"))

		// --- Then ---
		assert.NoError(t, err)
		want := "command `sub-b` with args [arg0 arg1]"
		assert.Equal(t, want, tst.Stdout())
	})

	t.Run("help requested", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := NewCommand("root", xclitest.DbgFunc)

		// --- When ---
		err := root.Execute(t.Context(), tst.Ring("-h"))

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "Usage of `root`:\n", tst.Stdout())
	})

	t.Run("error - parse", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t)
		root := fixture.TstCmd()

		// --- When ---
		err := root.Execute(t.Context(), tst.Ring("--unknown"))

		// --- Then ---
		assert.ErrorEqual(t, "flag provided but not defined: -unknown", err)
	})

	t.Run("error - run", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t)
		fn := func(context.Context, *CmdCtx) error { return ErrTest }
		root := NewCommand("root", fn)

		// --- When ---
		err := root.Execute(t.Context(), tst.Ring())

		// --- Then ---
		assert.ErrorIs(t, ErrTest, err)
	})

	t.Run("error - executed twice", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t)
		root := NewCommand("root", xclitest.NopFunc)
		assert.NoError(t, root.Execute(t.Context(), tst.Ring()))

		// --- When ---
		err := root.Execute(t.Context(), tst.Ring())

		// --- Then ---
		assert.ErrorIs(t, ErrParsed, err)
	})
}

func Test_Command_Parse(t *testing.T) {
	t.Run("parse flags", func(t *testing.T) {
		// --- Given ---
		cmd := fixture.TstCmd()
		cmd.Flags().String("str", "abc", "usage")

		// --- When ---
		err := cmd.Parse("--root", "abc", "--str", "xyz")

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "abc", cmd.GetFlagSet("root").GetString("root"))
		assert.Equal(t, "xyz", cmd.GetFlagSet("root").GetString("str"))
	})

	t.Run("first level subcommand flag and arguments", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "--sb", "abc", "arg0", "arg1"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
		want := "" +
			"cmd(sub-b): root --help false --root root-def\n" +
			"  cmd: sub-a --sa 42\n" +
			"  cmd: sub-b --help false --sb abc\n" +
			"    cmd: sub-b-a --help false --sba sba-def\n"
		assert.Equal(t, want, root.Describe())
		assert.Equal(t, []string{"arg0", "arg1"}, root.Args())
	})

	t.Run("subcommand flag after arguments", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "arg0", "--sb", "abc", "arg1"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "abc", root.Find("sub-b").Flags().GetString("sb"))
		assert.Equal(t, []string{"arg0", "arg1"}, root.Args())
	})

	t.Run("bool flag after arguments", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "arg0", "-h", "arg1"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
		assert.True(t, root.Find("sub-b").Flags().GetBool("help"))
		assert.Equal(t, []string{"arg0", "arg1"}, root.Args())
	})

	t.Run("flag with value after equals after arguments", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "arg0", "--sb=abc", "arg1"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "abc", root.Find("sub-b").Flags().GetString("sb"))
		assert.Equal(t, []string{"arg0", "arg1"}, root.Args())
	})

	t.Run("undefined dash arguments stay arguments", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "arg0", "-1", "-x", "-", "--sa"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
		want := []string{"arg0", "-1", "-x", "-", "--sa"}
		assert.Equal(t, want, root.Args())
	})

	t.Run("double dash ends the flags after arguments", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "arg0", "--", "--sb", "abc"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "sb-def", root.Find("sub-b").Flags().GetString("sb"))
		assert.Equal(t, []string{"arg0", "--sb", "abc"}, root.Args())
	})

	t.Run("error - flag value missing after arguments", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "arg0", "--sb"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.ErrorIs(t, xflag.ErrNeedsValue, err)
	})

	t.Run("error - unknown flag", func(t *testing.T) {
		// --- Given ---
		cmd := fixture.TstCmd()

		// --- When ---
		err := cmd.Parse("--unknown")

		// --- Then ---
		assert.ErrorEqual(t, "flag provided but not defined: -unknown", err)
	})

	t.Run("optional string flag", func(t *testing.T) {
		// --- Given ---
		cmd := fixture.TstCmd()
		cmd.Flags().String("str", "abc", "usage")

		// --- When ---
		err := cmd.Parse()

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "abc", cmd.GetFlagSet("root").GetString("str"))
	})

	t.Run("error - subcommand flag value", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-a", "--sa", "abc"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		want := `invalid value "abc" for flag -sa: parse error`
		assert.ErrorEqual(t, want, err)
	})

	t.Run("error - required flag not set", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmdRequired()
		args := []string{"sub-b", "sub-b-a"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.ErrorEqual(t, "`sb` flag is required for command `sub-b`", err)
	})

	t.Run("root help requested", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"--help"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
	})

	t.Run("subcommand help requested", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "--help"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
	})

	t.Run("sub subcommand help requested", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		args := []string{"sub-b", "sub-b-a", "--help"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
	})

	t.Run("subcommand help flag not defined", func(t *testing.T) {
		// --- Given ---
		subA := NewCommand("sub-a", xclitest.DbgFunc)
		root := NewCommand("root", xclitest.DbgFunc).Add(subA)
		args := []string{"sub-a", "--help"}

		// --- When ---
		err := root.Parse(args...)

		// --- Then ---
		assert.NoError(t, err)
	})

	t.Run("error - already parsed", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()
		assert.NoError(t, root.Parse())

		// --- When ---
		err := root.Parse("--root", "abc")

		// --- Then ---
		assert.ErrorIs(t, ErrParsed, err)
		assert.Equal(t, "root-def", root.Flags().GetString("root"))
	})
}

func Test_Command_Find(t *testing.T) {
	t.Run("find leaf command", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()

		// --- When ---
		have := root.Find("root", "sub-b", "sub-b-a")

		// --- Then ---
		assert.NotNil(t, have)
		assert.Equal(t, "sub-b-a", have.Name())
	})

	t.Run("find first level command", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()

		// --- When ---
		have := root.Find("root", "sub-b")

		// --- Then ---
		assert.NotNil(t, have)
		assert.Equal(t, "sub-b", have.Name())
	})

	t.Run("find root command", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()

		// --- When ---
		have := root.Find("root")

		// --- Then ---
		assert.NotNil(t, have)
		assert.Equal(t, "root", have.Name())
	})

	t.Run("unknown leaf command", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()

		// --- When ---
		have := root.Find("root", "sub-b", "sub-b-a", "sub-b-a-a")

		// --- Then ---
		assert.Nil(t, have)
	})

	t.Run("unknown command", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()

		// --- When ---
		have := root.Find("unknown")

		// --- Then ---
		assert.Nil(t, have)
	})

	t.Run("subcommand named like its parent", func(t *testing.T) {
		// --- Given ---
		sub := NewCommand("cmd", nil)
		root := NewCommand("cmd", nil).Add(sub)

		// --- When ---
		have := root.Find("cmd", "cmd")

		// --- Then ---
		assert.Same(t, sub, have)
	})

	t.Run("root name repeated", func(t *testing.T) {
		// --- Given ---
		root := fixture.TstCmd()

		// --- When ---
		have := root.Find("root", "root")

		// --- Then ---
		assert.Nil(t, have)
	})
}

func Test_Command_PreRun_RunPreRun(t *testing.T) {
	t.Run("returns command", func(t *testing.T) {
		// --- Given ---
		pre := func(ctx context.Context, _ *CmdCtx) (context.Context, error) {
			return ctx, nil
		}
		cmd := NewCommand("root", nil)

		// --- When ---
		have := cmd.PreRun(pre)

		// --- Then ---
		assert.Same(t, cmd, have)
	})

	t.Run("nil context keeps the previous one", func(t *testing.T) {
		// --- Given ---
		ctx := t.Context()
		pre := func(context.Context, *CmdCtx) (context.Context, error) {
			return nil, nil
		}
		cmd, ccx := xclitest.New(t).CmdAndCtx("root", nil)
		cmd.PreRun(pre)

		// --- When ---
		have, err := RunPreRun(ctx, ccx)

		// --- Then ---
		assert.NoError(t, err)
		assert.Same(t, ctx, have)
	})

	t.Run("error - pre run", func(t *testing.T) {
		// --- Given ---
		pre := func(_ context.Context, _ *CmdCtx) (context.Context, error) {
			return nil, ErrTest
		}
		cmd, ccx := xclitest.New(t).CmdAndCtx("root", nil)
		cmd.PreRun(pre)

		// --- When ---
		haveCtx, err := RunPreRun(t.Context(), ccx)

		// --- Then ---
		assert.Nil(t, haveCtx)
		assert.ErrorIs(t, ErrTest, err)
	})

	t.Run("error - stops at first failing pre run", func(t *testing.T) {
		// --- Given ---
		var pre0ran, pre1ran bool
		pre0 := func(_ context.Context, _ *CmdCtx) (context.Context, error) {
			pre0ran = true
			return nil, ErrTest
		}

		pre1 := func(ctx context.Context, _ *CmdCtx) (context.Context, error) {
			pre1ran = true
			return ctx, nil
		}

		cmd, ccx := xclitest.New(t).CmdAndCtx("root", nil)
		cmd.PreRun(pre0, pre1)

		// --- When ---
		haveCtx, err := RunPreRun(t.Context(), ccx)

		// --- Then ---
		assert.Nil(t, haveCtx)
		assert.ErrorIs(t, ErrTest, err)
		assert.True(t, pre0ran)
		assert.False(t, pre1ran)
	})
}

func Test_Command_PreRun_Run_RunPreRun(t *testing.T) {
	t.Run("pre-run of every command in chain", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStderr()
		root := fixture.TstCmdPreRun()
		root.MetaSet("my", 1)
		assert.NoError(t, root.Parse("sub-b", "sub-b-a"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		want := "dbg-pre: my: 1\n root: 1\n sub-b: 1\n sub-b-a: 1\n"
		assert.Equal(t, want, tst.Stderr())
		assert.Empty(t, root.Args())
	})

	t.Run("pre-run of some commands in chain", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStderr()
		root := fixture.TstCmdPreRun()
		root.MetaSet("my", 1)
		assert.NoError(t, root.Parse("sub-a", "sub-a-a"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "dbg-pre: my: 1\n root: 1\n sub-a-a: 1\n", tst.Stderr())
		assert.Empty(t, root.Args())
	})

	t.Run("error - root pre run", func(t *testing.T) {
		// --- Given ---
		pre := func(_ context.Context, _ *CmdCtx) (context.Context, error) {
			return nil, ErrTest
		}

		tst := ringtest.New(t)
		root := fixture.TstCmdPreRun().PreRun(pre)
		root.MetaSet("my", 1)
		assert.NoError(t, root.Parse("sub-a", "sub-a-a"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.ErrorIs(t, ErrTest, err)
		assert.Empty(t, root.Args())
	})
}

func Test_Command_Run(t *testing.T) {
	t.Run("run root without arguments", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := fixture.TstCmd()
		assert.NoError(t, root.Parse())

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "command `root` with args []", tst.Stdout())
		wantDesc := "" +
			"cmd(root): root --help false --root root-def\n" +
			"  cmd: sub-a --sa 42\n" +
			"  cmd: sub-b --help false --sb sb-def\n" +
			"    cmd: sub-b-a --help false --sba sba-def\n"
		assert.Equal(t, wantDesc, root.Describe())
	})

	t.Run("run root with flag", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := fixture.TstCmd()
		assert.NoError(t, root.Parse("--root", "abc"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "command `root` with args []", tst.Stdout())
		wantDesc := "" +
			"cmd(root): root --help false --root abc\n" +
			"  cmd: sub-a --sa 42\n" +
			"  cmd: sub-b --help false --sb sb-def\n" +
			"    cmd: sub-b-a --help false --sba sba-def\n"
		assert.Equal(t, wantDesc, root.Describe())
		assert.Empty(t, root.Args())
	})

	t.Run("run first level subcommand flag", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := fixture.TstCmd()
		assert.NoError(t, root.Parse("sub-b", "--sb", "abc", "arg0", "arg1"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "command `sub-b` with args [arg0 arg1]", tst.Stdout())
		wantDesc := "" +
			"cmd(sub-b): root --help false --root root-def\n" +
			"  cmd: sub-a --sa 42\n" +
			"  cmd: sub-b --help false --sb abc\n" +
			"    cmd: sub-b-a --help false --sba sba-def\n"
		assert.Equal(t, wantDesc, root.Describe())
		assert.Equal(t, []string{"arg0", "arg1"}, root.Args())
	})

	t.Run("subcommand flag and arguments", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := fixture.TstCmd()
		args := []string{"sub-b", "--sb", "abc", "arg0", "arg1"}
		assert.NoError(t, root.Parse(args...))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "command `sub-b` with args [arg0 arg1]", tst.Stdout())
		wantDesc := "" +
			"cmd(sub-b): root --help false --root root-def\n" +
			"  cmd: sub-a --sa 42\n" +
			"  cmd: sub-b --help false --sb abc\n" +
			"    cmd: sub-b-a --help false --sba sba-def\n"
		assert.Equal(t, wantDesc, root.Describe())
		assert.Equal(t, []string{"arg0", "arg1"}, root.Args())
	})

	t.Run("run usage", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t)
		var usageRan bool
		root := fixture.TstCmd()
		root.Flags().Usage = func() { usageRan = true }
		assert.NoError(t, root.Parse("--help"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		assert.True(t, usageRan)
		assert.Empty(t, root.Args())
	})

	t.Run("show help for subcommand", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := fixture.TstCmd()
		assert.NoError(t, root.Parse("sub-b", "-h"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		want := "" +
			"Usage of `root sub-b`:\n\n" +
			"  subcommand B\n" +
			"\n" +
			"OPTIONS:\n" +
			"  -h, --help    sub-b-help\n" +
			"      --sb      sb-help (default \"sb-def\")\n" +
			"\n" +
			"COMMANDS:\n" +
			"  sub-b-a       subcommand BA\n"
		assert.Equal(t, want, tst.Stdout())
		assert.Empty(t, root.Args())
	})

	t.Run("show help when help flag not defined", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := NewCommand("root", xclitest.DbgFunc)
		assert.NoError(t, root.Parse("--help"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, "Usage of `root`:\n", tst.Stdout())
	})

	t.Run("help before subcommand with required flag", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t).WetStdout()
		root := fixture.TstCmdRequired()
		assert.NoError(t, root.Parse("sub-b", "-h", "sub-b-a"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.NoError(t, err)
		want := "" +
			"Usage of `root sub-b sub-b-a`:\n\n" +
			"  subcommand BA\n" +
			"\n" +
			"OPTIONS:\n" +
			"  -h, --help    sub-b-a-help\n" +
			"      --sba     sba-help (default \"sba-def\")\n"
		assert.Equal(t, want, tst.Stdout())
		assert.Empty(t, root.Args())
	})

	t.Run("error - arguments count", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t)
		root := fixture.TstCmd()
		assert.NoError(t, root.Parse("sub-a", "--sa", "44", "arg0"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		want := "command `sub-a`: wrong number of arguments: want none, got 1"
		assert.ErrorEqual(t, want, err)
		assert.ErrorIs(t, ErrArgCount, err)
		assert.Equal(t, []string{"arg0"}, root.Args())
	})

	t.Run("error - unknown subcommand", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t)
		root := NewCommand("root", nil).Add(NewCommand("sub", nil))
		assert.NoError(t, root.Parse("sbu"))

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.ErrorIs(t, ErrUnkCommand, err)
		xrrtest.AssertEqual(t, "unknown command: `sbu`", err)
	})

	t.Run("error - not parsed", func(t *testing.T) {
		// --- Given ---
		tst := ringtest.New(t)
		root := fixture.TstCmd()

		// --- When ---
		err := root.Run(t.Context(), tst.Ring())

		// --- Then ---
		assert.ErrorIs(t, ErrNotParsed, err)
		assert.ErrorEqual(t, "command arguments not parsed", err)
	})
}

func Test_Command_GetFlagSet(t *testing.T) {
	// --- Given ---
	subA := NewCommand("sub-a", xclitest.DbgFunc)
	subA.Flags().Int("sa", 42, "sa-desc")

	subB := NewCommand("sub-b", xclitest.DbgFunc)
	subB.Flags().String("sb", "sb-def", "sb-desc")

	subBA := NewCommand("sub-b-a", xclitest.DbgFunc)
	subBA.Flags().String("sba", "sba-def", "sba-desc")
	subB.Add(subBA)

	root := NewCommand("root", xclitest.DbgFunc).Add(subA, subB)
	root.Flags().String("root", "root-def", "root-desc")

	t.Run("get default value of existing", func(t *testing.T) {
		// --- When ---
		have := subBA.GetFlagSet("root")

		// --- Then ---
		assert.Equal(t, "root-def", have.GetString("root"))
	})

	t.Run("unknown command", func(t *testing.T) {
		// --- When ---
		have := subBA.GetFlagSet("unknown")

		// --- Then ---
		assert.Nil(t, have)
	})

	t.Run("subcommand is not searched", func(t *testing.T) {
		// --- When ---
		have := root.GetFlagSet("sub-b-a")

		// --- Then ---
		assert.Nil(t, have)
	})

	t.Run("unknown root flag", func(t *testing.T) {
		// --- When ---
		have := subBA.GetFlagSet("root")

		// --- Then ---
		assert.Empty(t, have.GetString("unknown"))
		assert.Equal(t, "root", have.Name())
	})
}

func Test_Command_IsRoot(t *testing.T) {
	t.Run("is root", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("abc", nil)

		// --- When ---
		have := cmd.IsRoot()

		// --- Then ---
		assert.True(t, have)
	})

	t.Run("is not root", func(t *testing.T) {
		// --- Given ---
		cmd0 := NewCommand("abc", nil)
		cmd1 := NewCommand("def", nil)
		cmd0.Add(cmd1)

		// --- When ---
		have := cmd1.IsRoot()

		// --- Then ---
		assert.False(t, have)
	})
}

func Test_Command_FullName(t *testing.T) {
	t.Run("root command", func(t *testing.T) {
		// --- Given ---
		cmd := fixture.TstCmd()

		// --- When ---
		have := cmd.FullName()

		// --- Then ---
		assert.Equal(t, "root", have)
	})

	t.Run("subcommand", func(t *testing.T) {
		// --- Given ---
		cmd := fixture.TstCmd().Find("sub-b", "sub-b-a")

		// --- When ---
		have := cmd.FullName()

		// --- Then ---
		assert.Equal(t, "root sub-b sub-b-a", have)
	})
}

func Test_Command_Help(t *testing.T) {
	t.Run("help for root", func(t *testing.T) {
		// --- Given ---
		cmd := fixture.TstCmd()

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		want := "" +
			"Usage of `root`:\n\n" +
			"  main command\n\n" +
			"EXAMPLES:\n" +
			"  root --root-def abc    # using long form flag\n" +
			"  root -r abc\n" +
			"  root -r abc            # using short form flag\n" +
			"\n" +
			"OPTIONS:\n" +
			"  -h, --help    root-help\n" +
			"  -r, --root    root-help (default \"root-def\")\n" +
			"\n" +
			"COMMANDS:\n" +
			"  sub-a         subcommand A\n" +
			"  sub-b         subcommand B\n"
		assert.Equal(t, want, have)
	})

	t.Run("help for subcommand", func(t *testing.T) {
		// --- Given ---
		cmd := fixture.TstCmd().Find("root", "sub-b")

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		want := "" +
			"Usage of `root sub-b`:\n\n" +
			"  subcommand B\n" +
			"\n" +
			"OPTIONS:\n" +
			"  -h, --help    sub-b-help\n" +
			"      --sb      sb-help (default \"sb-def\")\n" +
			"\n" +
			"COMMANDS:\n" +
			"  sub-b-a       subcommand BA\n"
		assert.Equal(t, want, have)
	})

	t.Run("without short description", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("cmd", nil)

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		assert.Equal(t, "Usage of `cmd`:\n", have)
	})

	t.Run("with short description", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("cmd", nil).ShortDesc("short desc")

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		assert.Equal(t, "Usage of `cmd`:\n\n  short desc\n", have)
	})

	t.Run("with example", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("cmd", nil).Example("cmd", "do it")

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		want := "Usage of `cmd`:\n\nEXAMPLES:\n  cmd    # do it\n"
		assert.Equal(t, want, have)
	})

	t.Run("flag defaults", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("cmd", nil)
		cmd.Flags().String("str", "abc", "string flag")
		cmd.Flags().String("empty", "", "empty string flag")
		cmd.Flags().Int("int", 42, "int flag")
		cmd.Flags().Int("zero", 0, "zero int flag")
		cmd.Flags().Bool("bool", true, "bool flag")
		cmd.Flags().Bool("off", false, "false bool flag")

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		want := "" +
			"Usage of `cmd`:\n" +
			"\n" +
			"OPTIONS:\n" +
			"      --bool     bool flag (default true)\n" +
			"      --empty    empty string flag\n" +
			"      --int      int flag (default 42)\n" +
			"      --off      false bool flag\n" +
			"      --str      string flag (default \"abc\")\n" +
			"      --zero     zero int flag\n"
		assert.Equal(t, want, have)
	})

	t.Run("multi-line long description", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("cmd", nil).LongDesc("line 1\n\nline 3")

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		assert.Equal(t, "Usage of `cmd`:\n\n  line 1\n\n  line 3\n", have)
	})

	t.Run("with short and long description", func(t *testing.T) {
		// --- Given ---
		cmd := NewCommand("cmd", nil).
			ShortDesc("short desc").
			LongDesc("long desc")

		// --- When ---
		have := cmd.Help()

		// --- Then ---
		assert.Equal(t, "Usage of `cmd`:\n\n  long desc\n", have)
	})
}
