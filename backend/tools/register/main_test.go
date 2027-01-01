package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPascalAndLowerName(t *testing.T) {
	assert.Equal(t, "Sprint", pascal("sprint"))
	assert.Equal(t, "DictEntry", pascal("dict_entry"))
	assert.Equal(t, "DictEntry", pascal("dictEntry"))
	assert.Equal(t, "___", pascal("___"))

	assert.Equal(t, "", lowerName(""))
	assert.Equal(t, "dictEntry", lowerName("DictEntry"))
	assert.Equal(t, "a", lowerName("A"))
}

func TestServiceLineAndRouteAnchor(t *testing.T) {
	assert.Equal(t, "\tsprintService := service.NewSprintService(ctx, sprintRepo)", serviceLine("sprint", "Sprint", true))
	assert.Equal(t, "\tmeService := service.NewMeService(ctx, meServiceClient)", serviceLine("me", "Me", false))

	assert.Contains(t, routeAnchor("grpc"), "register:grpc-route")
	assert.Contains(t, routeAnchor("rest"), "register:rest-route")
}

func TestFindServerFileAndDetectRoutePkg(t *testing.T) {
	base := t.TempDir()
	srvDir := filepath.Join(base, "internal", "server")
	require.NoError(t, os.MkdirAll(srvDir, 0o755))

	// No anchor files yet
	_, _, err := findServerFile(base)
	assert.Error(t, err)

	// Add a test file with anchor (must be ignored)
	require.NoError(t, os.WriteFile(filepath.Join(srvDir, "grpc_test.go"), []byte("// register:grpc-param\n"), 0o644))
	_, _, err = findServerFile(base)
	assert.Error(t, err)

	// Add gRPC server file
	grpcPath := filepath.Join(srvDir, "grpc.go")
	grpcContent := "package server\n// register:grpc-param\nfunc f() { kanbanV1.RegisterBoardServiceServer(srv, s) }\n"
	require.NoError(t, os.WriteFile(grpcPath, []byte(grpcContent), 0o644))

	foundPath, flavor, err := findServerFile(base)
	require.NoError(t, err)
	assert.Equal(t, grpcPath, foundPath)
	assert.Equal(t, "grpc", flavor)

	pkg, err := detectRoutePkg(foundPath)
	require.NoError(t, err)
	assert.Equal(t, "kanbanV1", pkg)

	// File without Register call
	noPkgPath := filepath.Join(srvDir, "empty.go")
	require.NoError(t, os.WriteFile(noPkgPath, []byte("package server\n"), 0o644))
	_, err = detectRoutePkg(noPkgPath)
	assert.Error(t, err)

	// REST fallback
	restBase := t.TempDir()
	restDir := filepath.Join(restBase, "internal", "server")
	require.NoError(t, os.MkdirAll(restDir, 0o755))
	restPath := filepath.Join(restDir, "rest.go")
	restContent := "package server\n// register:rest-param\nfunc f() { frontV1.RegisterMeServiceHTTPServer(srv, s) }\n"
	require.NoError(t, os.WriteFile(restPath, []byte(restContent), 0o644))

	foundPath, flavor, err = findServerFile(restBase)
	require.NoError(t, err)
	assert.Equal(t, restPath, foundPath)
	assert.Equal(t, "rest", flavor)

	pkg, err = detectRoutePkg(foundPath)
	require.NoError(t, err)
	assert.Equal(t, "frontV1", pkg)
}

func TestHasAnchorAndApply(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "wiring.go")

	assert.False(t, hasAnchor(target, "// anchor"))

	content := "package main\r\n\t// ── register:repo ──\r\n\t// end\r\n"
	require.NoError(t, os.WriteFile(target, []byte(content), 0o644))
	assert.True(t, hasAnchor(target, "// ── register:repo ──"))
	assert.False(t, hasAnchor(target, "// missing"))

	// Missing anchor returns error
	err := apply(patch{
		path:    target,
		anchors: []string{"// does-not-exist", "\tline"},
		skipIf:  "never-matches",
	})
	assert.Error(t, err)

	// Valid patch inserts after anchor preserving CRLF
	err = apply(patch{
		path:    target,
		anchors: []string{"// missing", "\tskip", "// ── register:repo ──", "\tsprintRepo := data.NewSprintRepo(ctx, entClient)"},
		skipIf:  "data.NewSprintRepo(",
	})
	require.NoError(t, err)

	updated, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Contains(t, string(updated), "\r\n\tsprintRepo := data.NewSprintRepo(ctx, entClient)\r\n")

	// Second apply is idempotent (skipIf matches)
	err = apply(patch{
		path:    target,
		anchors: []string{"// ── register:repo ──", "\tdup := data.NewSprintRepo(ctx, entClient)"},
		skipIf:  "data.NewSprintRepo(|other",
	})
	require.NoError(t, err)
	updated2, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, string(updated), string(updated2))
}

func TestIndexOfAnchor(t *testing.T) {
	lines := []string{"pkg", "  // anchor  ", "end"}
	assert.Equal(t, 1, indexOfAnchor(lines, "// anchor"))
	assert.Equal(t, -1, indexOfAnchor(lines, "// none"))
}
