//go:build !treesitter

package indexer

// makeASTChunker reports that AST chunking is unavailable: it needs a build
// with the treesitter tag (and CGO).
func makeASTChunker(*Chunker) FileChunker {
	return nil
}
