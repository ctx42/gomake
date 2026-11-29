// SPDX-FileCopyrightText: (c) 2026 Rafal Zajac
// SPDX-License-Identifier: MIT

package parser

import (
	"go/ast"
	"go/doc"
	goparser "go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/ctx42/ring/pkg/ring"
	"github.com/ctx42/ring/pkg/ring/ringtest"
	"github.com/ctx42/testing/pkg/assert"
	"github.com/ctx42/testing/pkg/goldy"
	"github.com/ctx42/testing/pkg/must"
	"github.com/ctx42/testkit/pkg/modkit"
	"github.com/ctx42/testkit/pkg/pathkit"

	"github.com/ctx42/gomake/internal/mkf"
)

func Test_NewTargets(t *testing.T) {
	// --- When ---
	have := NewTargets()

	// --- Then ---
	assert.NotNil(t, have.unique)
	assert.NotNil(t, have.list)
	assert.False(t, have.sorted)
	assert.Equal(t, 0, have.Len())
}

func Test_TargetsFromList(t *testing.T) {
	t.Run("add", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "tgt0"}
		tgt1 := &mkf.Target{Name: "tgt1"}

		// --- When ---
		have, err := TargetsFromList(tgt0, tgt1)

		// --- Then ---
		assert.NoError(t, err)
		assert.Same(t, tgt0, have.Get("tgt0"))
		assert.Same(t, tgt1, have.Get("tgt1"))
		assert.Equal(t, 2, have.Len())
	})

	t.Run("error - duplicate", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "tgt0"}
		tgt1 := &mkf.Target{Name: "tgt0"}

		// --- When ---
		have, err := TargetsFromList(tgt0, tgt1)

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
		assert.Nil(t, have)
	})
}

func Test_targetsFromSpecs(t *testing.T) {
	t.Run("as regular targets", func(t *testing.T) {
		// --- Given ---
		impSpecs := []string{
			"github.com/ctx42/gomake/testdata/imports/pkg0",
			"github.com/ctx42/gomake/testdata/imports/pkg1",
			"github.com/ctx42/gomake/testdata/imports/pkg7",
		}

		// --- When ---
		have, err := targetsFromSpecs(ring.New(), impSpecs)

		// --- Then ---
		assert.NoError(t, err)
		want := []string{
			"pkg0",
			"pkg1",
			"print",
		}
		assert.Equal(t, want, have.Names())
	})

	t.Run("as built-in targets", func(t *testing.T) {
		// --- Given ---
		impSpecs := []string{
			"github.com/ctx42/gomake/testdata/imports/pkg0",
			"github.com/ctx42/gomake/testdata/imports/pkg1",
			"github.com/ctx42/gomake/testdata/imports/pkg7",
		}

		// --- When ---
		have, err := targetsFromSpecs(ring.New(), impSpecs, BuiltInCB)

		// --- Then ---
		assert.NoError(t, err)
		want := []string{
			":pkg0",
			":pkg1",
			":print",
		}
		assert.Equal(t, want, have.Names())
	})

	t.Run("build environment applied", func(t *testing.T) {
		// --- Given ---
		rng := ring.New()
		rng.EnvSet("GOOS", "windows")

		impSpecs := []string{
			"github.com/ctx42/gomake/testdata/imports/pkg0",
			"github.com/ctx42/gomake/testdata/imports/pkg1",
			"github.com/ctx42/gomake/testdata/imports/pkg7",
		}

		// --- When ---
		have, err := targetsFromSpecs(rng, impSpecs)

		// --- Then ---
		assert.NoError(t, err)
		want := []string{
			"basic-win",
			"pkg0",
			"pkg1",
			"print",
		}
		assert.Equal(t, want, have.Names())
	})

	t.Run("error - duplicated target", func(t *testing.T) {
		// --- Given ---
		rng := SetBuildTag(ring.New())

		// Both packages expose hello/bye; the tagged one needs the gomake
		// build tag so go list includes its files.
		impSpecs := []string{
			"github.com/ctx42/gomake/testdata/projects/simple_tagged/project",
			"github.com/ctx42/gomake/testdata/projects/simple_untagged/project",
		}

		// --- When ---
		have, err := targetsFromSpecs(rng, impSpecs)

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
		assert.Nil(t, have)
	})

	t.Run("error - invalid import", func(t *testing.T) {
		// --- Given ---
		impSpecs := []string{
			"github.com/ctx42/gomake/testdata/projects/empty",
		}

		// --- When ---
		have, err := targetsFromSpecs(ring.New(), impSpecs, BuiltInCB)

		// --- Then ---
		assert.ErrorIs(t, ErrGoList, err)
		assert.Nil(t, have)
	})

	t.Run("error - missing import spec", func(t *testing.T) {
		// --- Given ---
		impSpecs := []string{
			"github.com/ctx42/gomake/pkg/not_existing",
		}

		// --- When ---
		hTgs, err := targetsFromSpecs(ring.New(), impSpecs)

		// --- Then ---
		assert.ErrorIs(t, ErrGoList, err)
		assert.Nil(t, hTgs)
	})

	t.Run("error - makefile instance", func(t *testing.T) {
		// --- Given ---
		impSpecs := []string{
			"testdata/not_existing",
		}

		// --- When ---
		hTgs, err := targetsFromSpecs(ring.New(), impSpecs)

		// --- Then ---
		assert.ErrorIs(t, ErrGoList, err)
		assert.Nil(t, hTgs)
	})
}

func Test_TargetsFromImports(t *testing.T) {
	t.Run("namespace on root targets", func(t *testing.T) {
		// --- Given ---
		imports := []Import{
			{
				Path:      "github.com/ctx42/gomake/testdata/imports/pkg0",
				Namespace: "myns",
			},
		}

		// --- When ---
		have, err := TargetsFromImports(ring.New(), "", imports)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, []string{"myns:pkg0"}, have.Names())
	})

	t.Run("mixed case namespace", func(t *testing.T) {
		// --- Given ---
		imports := []Import{
			{
				Path:      "github.com/ctx42/gomake/testdata/imports/pkg0",
				Namespace: "MyNS",
			},
		}

		// --- When ---
		have, err := TargetsFromImports(ring.New(), "", imports)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, []string{"myns:pkg0"}, have.Names())
	})

	t.Run("namespace prefixes type-based targets", func(t *testing.T) {
		// --- Given ---
		imports := []Import{
			{
				Path:      "github.com/ctx42/gomake/testdata/imports/pkg4",
				Namespace: "myns",
			},
		}

		// --- When ---
		have, err := TargetsFromImports(ring.New(), "", imports)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, []string{"myns:ns:m0", "myns:ns:m1"}, have.Names())
	})

	t.Run("empty namespace leaves targets unprefixed", func(t *testing.T) {
		// --- Given ---
		imports := []Import{
			{Path: "github.com/ctx42/gomake/testdata/imports/pkg0"},
		}

		// --- When ---
		have, err := TargetsFromImports(ring.New(), "", imports)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, []string{"pkg0"}, have.Names())
	})

	t.Run("namespace applied to built-in targets", func(t *testing.T) {
		// --- Given ---
		imports := []Import{
			{
				Path:      "github.com/ctx42/gomake/testdata/imports/pkg0",
				Namespace: "myns",
			},
		}

		// --- When ---
		have, err := TargetsFromImports(ring.New(), "", imports, BuiltInCB)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, []string{":myns:pkg0"}, have.Names())
	})
}

func Test_Targets_Len(t *testing.T) {
	// --- Given ---
	tgs := must.Value(TargetsFromList(&mkf.Target{Name: "a"}))

	// --- When ---
	have := tgs.Len()

	// --- Then ---
	assert.Equal(t, 1, have)
}

func Test_Targets_Add(t *testing.T) {
	t.Run("add not existing", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "tgt0"}
		tgs := NewTargets()

		// --- When ---
		err := tgs.Add(tgt0)

		// --- Then ---
		assert.NoError(t, err)
		assert.Same(t, tgt0, tgs.Get("tgt0"))
		assert.Equal(t, 1, tgs.Len())
	})

	t.Run("add existing", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "tgt0"}
		tgt1 := &mkf.Target{Name: "tgt0"}

		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0))

		// --- When ---
		err := tgs.Add(tgt1)

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
		assert.Equal(t, 1, tgs.Len())
	})

	t.Run("add nothing", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(&mkf.Target{Name: "tgt0"}))

		// --- When ---
		err := tgs.Add()

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, 1, tgs.Len())
	})

	t.Run("zero value", func(t *testing.T) {
		// --- Given ---
		var tgs Targets
		tgt := &mkf.Target{Name: "build"}

		// --- When ---
		err := tgs.Add(tgt)

		// --- Then ---
		assert.NoError(t, err)
		assert.Same(t, tgt, tgs.Get("build"))
	})

	t.Run("error - duplicate leaves collection unchanged", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		must.Nil(tgs.Add(&mkf.Target{Name: "b"}))

		// --- When ---
		err := tgs.Add(&mkf.Target{Name: "a"}, &mkf.Target{Name: "b"})

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
		assert.Equal(t, []string{"b"}, tgs.Names())
	})

	t.Run("error - duplicate within batch", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		err := tgs.Add(&mkf.Target{Name: "a"}, &mkf.Target{Name: "a"})

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
		assert.Equal(t, 0, tgs.Len())
	})
}

func Test_Targets_has(t *testing.T) {
	t.Run("has", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		tgt0 := &mkf.Target{Name: "tgt0"}
		tgt1 := &mkf.Target{Name: "tgt1"}
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.has("tgt0")

		// --- Then ---
		assert.True(t, have)
	})

	t.Run("doesnt has", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		tgt0 := &mkf.Target{Name: "tgt0"}
		tgt1 := &mkf.Target{Name: "tgt1"}
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.has("tgt3")

		// --- Then ---
		assert.False(t, have)
	})

	t.Run("empty collection", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		have := tgs.has("tgt3")

		// --- Then ---
		assert.False(t, have)
	})
}

func Test_Targets_addFunc(t *testing.T) {
	absPath := modkit.Path("testdata/projects/showcase_targets/project")

	t.Run("add not existing", func(t *testing.T) {
		// --- Given ---
		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()

		// --- When ---
		err := tgs.addFunc(tst.pkg, tst.docPkg.Funcs...)

		// --- Then ---
		assert.NoError(t, err)
		want := []string{
			"basic",
			"basic-args",
			"basic-env",
			"long",
			"panic-string",
			"print-args",
			"say-hello",
		}
		assert.Equal(t, want, tgs.Names())
	})

	t.Run("add existing", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		tst := NewTestHelper(t, ring.New(), absPath)
		assert.NoError(t, tgs.addFunc(tst.pkg, tst.docPkg.Funcs...))

		// --- When ---
		err := tgs.addFunc(tst.pkg, tst.docPkg.Funcs...)

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
		assert.Len(t, 7, tgs.List())
	})

	t.Run("error - aliased parameters", func(t *testing.T) {
		// --- Given ---
		src := "" +
			"package main\n" +
			"\n" +
			"import (\n" +
			"\t\"context\"\n" +
			"\n" +
			"\tr \"github.com/ctx42/ring/pkg/ring\"\n" +
			")\n" +
			"\n" +
			"func Aliased(ctx context.Context, rng *r.Ring) error {\n" +
			"\treturn nil\n" +
			"}\n"
		set := token.NewFileSet()
		fil := must.Value(goparser.ParseFile(set, "makefile.go", src, 0))
		docPkg := must.Value(doc.NewFromFiles(set, []*ast.File{fil}, "main"))
		pkg := &Package{
			Name:  "main",
			files: map[string]*ast.File{"makefile.go": fil},
		}
		tgs := NewTargets()

		// --- When ---
		err := tgs.addFunc(pkg, docPkg.Funcs...)

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, 0, tgs.Len())
		assert.Equal(t, []string{"Aliased"}, tgs.skips)
	})
}

func Test_Targets_addType(t *testing.T) {
	t.Run("add targets across files", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_targets/project")
		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()

		// --- When ---
		err := tgs.addType(tst.pkg, tst.docPkg.Types...)

		// --- Then ---
		assert.NoError(t, err)

		// makefile_ns_0.go
		assert.NotNil(t, tgs.Get("ns0:hello"))
		assert.NotNil(t, tgs.Get("ns0:ns1:hello"))
		assert.NotNil(t, tgs.Get("kebab-case:hello-world"))
		assert.NotNil(t, tgs.Get("ns0:ns1:ns2:hello-hello"))

		// makefile_ns_1.go
		assert.NotNil(t, tgs.Get("ns0:ns3:hello"))
		assert.NotNil(t, tgs.Get("ns0:ns3:ns4:hello"))

		// makefile_ns_with_default.go
		assert.NotNil(t, tgs.Get("ns-def"))
	})

	t.Run("file with incomplete namespaces", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_targets/project")
		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()

		// --- When ---
		err := tgs.addType(tst.pkg, tst.docPkg.Types...)

		// --- Then ---
		assert.NoError(t, err)
		for _, name := range tgs.Names() {
			assert.False(t, strings.HasPrefix(name, "not"), name)
		}
		assert.NotEmpty(t, tgs.Names())
	})

	t.Run("add existing", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_targets/project")
		tgs := NewTargets()
		tst := NewTestHelper(t, ring.New(), absPath)
		assert.NoError(t, tgs.addType(tst.pkg, tst.docPkg.Types...))

		// --- When ---
		err := tgs.addType(tst.pkg, tst.docPkg.Types...)

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
	})

	t.Run("add namespace with default", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_targets/project")
		tgs := NewTargets()
		tst := NewTestHelper(t, ring.New(), absPath)

		// --- When ---
		err := tgs.addType(tst.pkg, tst.docPkg.Types...)

		// --- Then ---
		assert.NoError(t, err)
		assert.NotNil(t, tgs.Get("ns-def:hello"))
		assert.NotNil(t, tgs.Get("ns-def:world"))
		assert.NotNil(t, tgs.Get("ns-def"))
	})
}

func Test_Targets_addMethods(t *testing.T) {
	t.Run("adds and skips", func(t *testing.T) {
		// --- Given ---
		src := "" +
			"package main\n" +
			"\n" +
			"import (\n" +
			"\t\"context\"\n" +
			"\n" +
			"\tr \"github.com/ctx42/ring/pkg/ring\"\n" +
			")\n" +
			"\n" +
			"type NS struct{} //gomake:ns_root\n" +
			"\n" +
			"func (NS) Aliased(ctx context.Context, rng *r.Ring) error {\n" +
			"\treturn nil\n" +
			"}\n" +
			"\n" +
			"func (NS) Helper() {}\n"
		set := token.NewFileSet()
		fil := must.Value(goparser.ParseFile(
			set, "makefile.go", src, goparser.ParseComments,
		))
		docPkg := must.Value(doc.NewFromFiles(set, []*ast.File{fil}, "main"))
		pkg := &Package{
			Name:  MainName,
			files: map[string]*ast.File{"makefile.go": fil},
		}
		tgs := NewTargets()

		// --- When ---
		err := tgs.addMethods(pkg, docPkg.Types[0].Methods, "ns")

		// --- Then ---
		assert.NoError(t, err)
		assert.Equal(t, 0, tgs.Len())
		assert.Equal(t, []string{"Aliased"}, tgs.skips)
	})

	t.Run("error - duplicate", func(t *testing.T) {
		// --- Given ---
		tst := NewTestHelper(
			t,
			ring.New(),
			modkit.Path("testdata/projects/showcase_targets/project"),
		)
		met, nsp := tst.Method("NS0", "Hello")
		tgs := NewTargets()
		must.Nil(tgs.addMethods(tst.pkg, []*doc.Func{met}, nsp...))

		// --- When ---
		err := tgs.addMethods(tst.pkg, []*doc.Func{met}, nsp...)

		// --- Then ---
		assert.ErrorIs(t, ErrDupTarget, err)
	})
}

func Test_Targets_reportSkips(t *testing.T) {
	// --- Given ---
	tst := ringtest.New(t).WetStderr()
	rng := tst.Ring()

	tgs := NewTargets()
	tgs.noteSkip("Aliased")

	// --- When ---
	tgs.reportSkips(rng)

	// --- Then ---
	want := "gomake: skipping Aliased: " +
		"aliased context or ring parameter\n"
	assert.Equal(t, want, tst.Stderr())
}

func Test_nsReachable_tabular(t *testing.T) {
	tt := []struct {
		testN string

		pkg  string
		typ  string
		want bool
	}{
		{"main exported", MainName, "Tools", true},
		{"main unexported", MainName, "tools", true},
		{"import exported", "lib", "Tools", true},
		{"import unexported", "lib", "tools", false},
	}

	for _, tc := range tt {
		t.Run(tc.testN, func(t *testing.T) {
			// --- Given ---
			pkg := &Package{Name: tc.pkg}
			typ := &doc.Type{Name: tc.typ}

			// --- When ---
			have := nsReachable(pkg, typ)

			// --- Then ---
			assert.Equal(t, tc.want, have)
		})
	}
}

func Test_Targets_sort(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		tgs.sort()

		// --- Then ---
		assert.Equal(t, 0, tgs.Len())
	})

	t.Run("sorts", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		tgt1 := &mkf.Target{Name: "b"}
		tgt0 := &mkf.Target{Name: "a"}
		assert.NoError(t, tgs.Add(tgt1, tgt0))

		// --- When ---
		tgs.sort()

		// --- Then ---
		assert.True(t, tgs.sorted)
		assert.Equal(t, []*mkf.Target{tgt0, tgt1}, tgs.list)
	})
}

func Test_Targets_Get(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		have := tgs.Get("abc")

		// --- Then ---
		assert.Nil(t, have)
	})

	t.Run("get specific", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		tgt0 := &mkf.Target{Name: "a"}
		tgt1 := &mkf.Target{Name: "b"}
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.Get("b")

		// --- Then ---
		assert.Same(t, tgt1, have)
	})
}

func Test_Targets_List(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(&mkf.Target{Name: "b"}))
		assert.NoError(t, tgs.Add(&mkf.Target{Name: "a"}))

		// --- When ---
		have := tgs.List()

		// --- Then ---
		var haveNames []string
		for _, info := range have {
			haveNames = append(haveNames, info.Name)
		}
		assert.Equal(t, []string{"a", "b"}, haveNames)
	})

	t.Run("empty", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		have := tgs.List()

		// --- Then ---
		assert.Len(t, 0, have)
		assert.NotNil(t, have)
	})

	t.Run("add makes it sort again", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(&mkf.Target{Name: "c"}))
		assert.NoError(t, tgs.Add(&mkf.Target{Name: "b"}))
		tgs.sort()
		assert.NoError(t, tgs.Add(&mkf.Target{Name: "a"}))

		// --- When ---
		have := tgs.List()

		// --- Then ---
		var haveNames []string
		for _, info := range have {
			haveNames = append(haveNames, info.Name)
		}
		assert.Equal(t, []string{"a", "b", "c"}, haveNames)
	})
}

func Test_Targets_Names(t *testing.T) {
	t.Run("list is sorted", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "tgt0"}
		tgt1 := &mkf.Target{Name: "tgt1"}

		tgt2 := &mkf.Target{Name: "tgt2"}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt2, tgt0, tgt1))

		// --- When ---
		have := tgs.Names()

		// --- Then ---
		assert.Equal(t, []string{"tgt0", "tgt1", "tgt2"}, have)
	})

	t.Run("empty list", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		have := tgs.Names()

		// --- Then ---
		assert.Equal(t, []string{}, have)
		assert.NotNil(t, have)
	})
}

func Test_Targets_markDefault(t *testing.T) {
	t.Run("empty collection", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		have := tgs.markDefault("", "tgt0")

		// --- Then ---
		assert.Equal(t, "", have)
	})

	t.Run("mark proper target", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "tgt0", DefRef: "Tgt0"}
		tgt1 := &mkf.Target{Name: "tgt1", DefRef: "Tgt1"}

		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.markDefault("", "Tgt0")

		// --- Then ---
		assert.Equal(t, "tgt0", have)
		assert.True(t, tgs.Get("tgt0").Default)
		assert.False(t, tgs.Get("tgt1").Default)
	})

	t.Run("change default target", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "tgt0", DefRef: "Tgt0", Default: true}
		tgt1 := &mkf.Target{Name: "tgt1", DefRef: "Tgt1", Default: false}

		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.markDefault("", "Tgt1")

		// --- Then ---
		assert.Equal(t, "tgt1", have)
		assert.False(t, tgs.Get("tgt0").Default)
		assert.True(t, tgs.Get("tgt1").Default)
	})

	t.Run("import path", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{Name: "one", DefRef: "git.Build", ImpSpec: "a/git"}
		tgt1 := &mkf.Target{Name: "two", DefRef: "git.Build", ImpSpec: "b/git"}

		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.markDefault("b/git", "git.Build")

		// --- Then ---
		assert.Equal(t, "two", have)
		assert.False(t, tgs.Get("one").Default)
		assert.True(t, tgs.Get("two").Default)
	})
}

func Test_BuiltInCB(t *testing.T) {
	// --- Given ---
	tgt0 := &mkf.Target{Name: "tgt0", Default: true}
	tgt1 := &mkf.Target{Name: "tgt1"}
	tgt2 := &mkf.Target{Name: "tgt2"}
	tgs := must.Value(TargetsFromList(tgt0, tgt1, tgt2))

	// --- When ---
	tgs.Map(BuiltInCB)

	// --- Then ---
	want := []string{
		":tgt0",
		":tgt1",
		":tgt2",
	}
	assert.Equal(t, want, tgs.Names())
	assert.HasKey(t, ":tgt0", tgs.unique)
	assert.HasKey(t, ":tgt1", tgs.unique)
	assert.HasKey(t, ":tgt2", tgs.unique)
	assert.False(t, tgs.Get(":tgt0").Default)
}

func Test_Targets_Map(t *testing.T) {
	// --- Given ---
	tgt0 := &mkf.Target{Name: "tgt0"}
	tgt1 := &mkf.Target{Name: "tgt1"}

	tgs := NewTargets()
	assert.NoError(t, tgs.Add(tgt0, tgt1))

	fn := func(tgs *Targets, tgt *mkf.Target) {
		delete(tgs.unique, tgt.Name)
		tgt.Name = ":" + tgt.Name
		tgt.Doc = "abc"
		tgs.unique[tgt.Name] = struct{}{}
	}

	// --- When ---
	tgs.Map(fn)

	// --- Then ---
	assert.Equal(t, "abc", tgs.Get(":tgt0").Doc)
	assert.Equal(t, "abc", tgs.Get(":tgt1").Doc)
	assert.Equal(t, 2, tgs.Len())
}

func Test_Targets_reserve(t *testing.T) {
	// --- Given ---
	tgs := NewTargets()

	// --- When ---
	tgs.reserve("git", "Build")

	// --- Then ---
	assert.Equal(t, []string{"git", "Build"}, tgs.reserved)
}

func Test_Targets_goImports(t *testing.T) {
	t.Run("no imports", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		have := tgs.goImports()

		// --- Then ---
		assert.Equal(t, "", have)
	})

	t.Run("imports", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{
			Name:    "a",
			PkgName: "pkg1",
			ImpSpec: "git.com/prj/pkg1",
		}
		tgt1 := &mkf.Target{
			Name:    "b",
			PkgName: "pkg2",
			ImpSpec: "git.com/prj/pkg2",
		}
		tgt2 := &mkf.Target{
			Name:    "c",
			PkgName: "pkg3",
			ImpSpec: "git.com/prj/pkg3",
		}

		tgt3 := &mkf.Target{Name: "e", PkgName: "main", ImpSpec: ""}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1, tgt2, tgt3))

		// --- When ---
		have := tgs.goImports()

		// --- Then ---
		want := "\n" +
			"\"git.com/prj/pkg1\"\n" +
			"\"git.com/prj/pkg2\"\n" +
			"\"git.com/prj/pkg3\"\n"
		assert.Equal(t, want, have)
	})

	t.Run("local target without main package name", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{
			Name:    "a",
			PkgName: "pkg1",
			ImpSpec: "git.com/prj/pkg1",
		}

		tgt1 := &mkf.Target{Name: "b", PkgName: "lib", ImpSpec: ""}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.goImports()

		// --- Then ---
		assert.Equal(t, "\n\"git.com/prj/pkg1\"\n", have)
	})

	t.Run("duplicates are removed", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{
			Name:    "a",
			PkgName: "pkg1",
			ImpSpec: "git.com/prj/pkg1",
		}
		tgt1 := &mkf.Target{
			Name:    "b",
			PkgName: "pkg1",
			ImpSpec: "git.com/prj/pkg1",
		}

		tgt2 := &mkf.Target{
			Name:    "c",
			PkgName: "pkg3",
			ImpSpec: "git.com/prj/pkg3",
		}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1, tgt2))

		// --- When ---
		have := tgs.goImports()

		// --- Then ---
		want := "\n" +
			"\"git.com/prj/pkg1\"\n" +
			"\"git.com/prj/pkg3\"\n"
		assert.Equal(t, want, have)
	})

	t.Run("reserves context ring mkf targets tgt names", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{
			Name: "a", PkgName: "context", ImpSpec: "example.com/ctx",
		}
		tgt1 := &mkf.Target{
			Name: "b", PkgName: "ring", ImpSpec: "example.com/rng",
		}
		tgt2 := &mkf.Target{
			Name: "c", PkgName: "targets", ImpSpec: "example.com/tgs",
		}

		tgt3 := &mkf.Target{
			Name: "d", PkgName: "tgt", ImpSpec: "example.com/tgt",
		}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1, tgt2, tgt3))

		// --- When ---
		have := tgs.goImports()

		// --- Then ---
		assert.Contain(t, "context2 ", have)
		assert.Contain(t, "ring2 ", have)
		assert.Contain(t, "targets2 ", have)
		assert.Contain(t, "tgt2 ", have)
	})

	t.Run("same package name gets aliases", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{
			Name:    "a",
			PkgName: "git",
			ImpSpec: "example.com/one/git",
		}

		tgt1 := &mkf.Target{
			Name:    "b",
			PkgName: "git",
			ImpSpec: "example.com/two/git",
		}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.goImports()

		// --- Then ---
		// Sorted by import path; first keeps default name, second aliases.
		want := "\n" +
			"\"example.com/one/git\"\n" +
			"git2 \"example.com/two/git\"\n"
		assert.Equal(t, want, have)
	})

	t.Run(
		"alias does not collide with natural package name",
		func(t *testing.T) {
			// --- Given ---
			// Two packages named "foo" force foo2; a third package literally
			// named "foo2" must get a free alias (foo3), not a redeclared foo2.
			tgt0 := &mkf.Target{
				Name: "a", PkgName: "foo", ImpSpec: "example.com/a/foo",
			}

			tgt1 := &mkf.Target{
				Name: "b", PkgName: "foo", ImpSpec: "example.com/b/foo",
			}
			tgt2 := &mkf.Target{
				Name: "c", PkgName: "foo2", ImpSpec: "example.com/c/foo2",
			}

			tgs := NewTargets()
			assert.NoError(t, tgs.Add(tgt0, tgt1, tgt2))

			// --- When ---
			have := tgs.goImports()

			// --- Then ---
			want := "\n" +
				"\"example.com/a/foo\"\n" +
				"foo2 \"example.com/b/foo\"\n" +
				"foo3 \"example.com/c/foo2\"\n"
			assert.Equal(t, want, have)
		})

	t.Run("imports from showcase example", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_imports/project")
		pmf := must.Value(NewMakefile(ring.New(), absPath))

		// --- When ---
		have := pmf.Targets.goImports()

		// --- Then ---
		want := "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg0"` + "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg1"` + "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg2"` + "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg9"` + "\n"
		assert.Equal(t, want, have)
	})

	t.Run("imports from showcase example GOOS windows", func(t *testing.T) {
		// --- Given ---
		rng := ring.New()
		rng.EnvSet("GOOS", "windows")

		absPath := modkit.Path("testdata/projects/showcase_imports/project")
		pmf := must.Value(NewMakefile(rng, absPath))

		// --- When ---
		have := pmf.Targets.goImports()

		// --- Then ---
		want := "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg0"` + "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg1"` + "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg2"` + "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg3"` + "\n" +
			`"github.com/ctx42/gomake/testdata/imports/pkg9"` + "\n"
		assert.Equal(t, want, have)
	})
}

func Test_Targets_goCode(t *testing.T) {
	t.Run("target from main package", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_targets/project")
		gfp := pathkit.AbsPath(t, "testdata/target_from_main.gld")
		gfd := map[string]any{"prj_root": modkit.Root()}
		gld := goldy.Open(t, gfp, goldy.WithData(gfd))

		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()
		assert.NoError(t, tgs.addFunc(tst.pkg, tst.Func("Basic")))

		// --- When ---
		have := tgs.goCode(false)

		// --- Then ---
		assert.Equal(t, gld.String(), have)
	})

	t.Run("target from imported package", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/imports/pkg1")
		gfp := pathkit.AbsPath(t, "testdata/target_from_imported.gld")
		gfd := map[string]any{"prj_root": modkit.Root()}
		gld := goldy.Open(t, gfp, goldy.WithData(gfd))

		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()
		assert.NoError(t, tgs.addFunc(tst.pkg, tst.Func("Pkg1")))

		// --- When ---
		have := tgs.goCode(false)

		// --- Then ---
		assert.Equal(t, gld.String(), have)
	})

	t.Run("namespaced target from main package", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_targets/project")
		gfp := pathkit.AbsPath(t, "testdata/target_from_main_ns.gld")
		gfd := map[string]any{"prj_root": modkit.Root()}
		gld := goldy.Open(t, gfp, goldy.WithData(gfd))

		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()
		assert.NoError(t, tgs.addType(tst.pkg, tst.Type("NS0")))

		// --- When ---
		have := tgs.goCode(false)

		// --- Then ---
		assert.Equal(t, gld.String(), have)
	})

	t.Run("namespaced target from imported package", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/imports/pkg4")
		gfp := pathkit.AbsPath(t, "testdata/target_from_imported_ns.gld")
		gfd := map[string]any{"prj_root": modkit.Root()}
		gld := goldy.Open(t, gfp, goldy.WithData(gfd))

		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()
		assert.NoError(t, tgs.addType(tst.pkg, tst.Type("NS")))

		// --- When ---
		have := tgs.goCode(false)

		// --- Then ---
		assert.Equal(t, gld.String(), have)
	})

	t.Run("targets with core qualified identifier", func(t *testing.T) {
		// --- Given ---
		absPath := modkit.Path("testdata/projects/showcase_targets/project")
		gfp := pathkit.AbsPath(t, "testdata/target_qualified_code.gld")
		gfd := map[string]any{"prj_root": modkit.Root()}
		gld := goldy.Open(t, gfp, goldy.WithData(gfd))

		tst := NewTestHelper(t, ring.New(), absPath)
		tgs := NewTargets()
		assert.NoError(t, tgs.addFunc(tst.pkg, tst.Func("Basic")))

		// --- When ---
		have := tgs.goCode(true)

		// --- Then ---
		assert.Equal(t, gld.String(), have)
	})

	t.Run("no targets", func(t *testing.T) {
		// --- Given ---
		tgs := NewTargets()

		// --- When ---
		have := tgs.goCode(false)

		// --- Then ---
		assert.Equal(t, "targets := make([]*Target, 0)", have)
	})

	t.Run("first target hidden", func(t *testing.T) {
		// --- Given ---
		gfp := pathkit.AbsPath(t, "testdata/targets_first_hidden.gld")
		gfd := map[string]any{"prj_root": modkit.Root()}
		gld := goldy.Open(t, gfp, goldy.WithData(gfd))

		tgt0 := &mkf.Target{
			Name:    "a",
			PkgName: "pkg1",
			CodeRef: "pkg1.Target",
			ImpSpec: "git.com/prj/pkg1",
			Hidden:  true,
		}

		tgt1 := &mkf.Target{
			Name:    "b",
			PkgName: "pkg2",
			CodeRef: "pkg2.Target",
			ImpSpec: "git.com/prj/pkg2",
			Hidden:  false,
		}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.goCode(false)

		// --- Then ---
		assert.Equal(t, gld.String(), have)
	})

	t.Run("method VarName unique per aliased import", func(t *testing.T) {
		// --- Given ---
		tgt0 := &mkf.Target{
			Name:     "a:m",
			PkgName:  "git",
			ImpSpec:  "example.com/one/git",
			Receiver: "NS",
			VarName:  "_vgitNS",
			CodeRef:  "_vgitNS.M",
			FuncName: "M",
		}

		tgt1 := &mkf.Target{
			Name:     "b:m",
			PkgName:  "git",
			ImpSpec:  "example.com/two/git",
			Receiver: "NS",
			VarName:  "_vgitNS",
			CodeRef:  "_vgitNS.M",
			FuncName: "M",
		}
		tgs := NewTargets()
		assert.NoError(t, tgs.Add(tgt0, tgt1))

		// --- When ---
		have := tgs.goCode(false)

		// --- Then ---
		assert.Contain(t, "var _vgitNS git.NS\n", have)
		assert.Contain(t, "var _vgit2NS git2.NS\n", have)
		assert.Contain(t, "return _vgitNS.M(ctx, rng)", have)
		assert.Contain(t, "return _vgit2NS.M(ctx, rng)", have)
	})
}
