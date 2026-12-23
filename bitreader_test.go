package llvm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseBitcodeFileLazy(t *testing.T) {
	ctx := NewContext()
	defer ctx.Dispose()
	src := ctx.NewModule("src")
	defer src.Dispose()
	fn := AddFunction(src, "fn", FunctionType(ctx.VoidType(), nil, false))
	b := ctx.NewBuilder()
	defer b.Dispose()
	b.SetInsertPointAtEnd(ctx.AddBasicBlock(fn, "entry"))
	b.CreateRetVoid()
	path := filepath.Join(t.TempDir(), "src.bc")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteBitcodeToFile(src, f); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	lazy, err := ctx.ParseBitcodeFileLazy(path)
	if err != nil {
		t.Fatal(err)
	}
	fn = lazy.NamedFunction("fn")
	if fn.IsDeclaration() {
		t.Error("function is a declaration")
	}
	if n := fn.BasicBlocksCount(); n != 0 {
		t.Errorf("function has %d basic blocks before LLVM needs its body", n)
	}

	dest := ctx.NewModule("dest")
	defer dest.Dispose()
	if err := LinkModules(dest, lazy); err != nil {
		t.Fatal(err)
	}
	if n := dest.NamedFunction("fn").BasicBlocksCount(); n != 1 {
		t.Errorf("linked function has %d basic blocks, want 1", n)
	}

	if _, err := ctx.ParseBitcodeFileLazy(filepath.Join(t.TempDir(), "missing.bc")); err == nil {
		t.Error("no error for a missing file")
	}
}
