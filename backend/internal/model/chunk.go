package model

import "time"

// Document represents a text document to be processed.
type Document struct {
	ID        string                 `json:"id"`
	Content   string                 `json:"content"`
	Chunks    []*EnhancedChunk       `json:"-"`                  // Enhanced chunks with metadata
	Source    string                 `json:"source,omitempty"`   // e.g., filename
	Metadata  map[string]interface{} `json:"metadata,omitempty"` // Document-level metadata
	DocType   string                 `json:"doc_type,omitempty"` // e.g., "resume", "bible", "article"
	CreatedAt time.Time              `json:"created_at"`
}

// EnhancedChunk represents a piece of a document with rich metadata and relationships.
type EnhancedChunk struct {
	ID         string    `json:"id"`
	DocumentID string    `json:"document_id"`
	Text       string    `json:"text"`
	Embedding  []float32 `json:"-"`

	// Hierarchical information
	ParentChunkID *string  `json:"parent_chunk_id,omitempty"` // For parent-child relationships
	ChildChunkIDs []string `json:"child_chunk_ids,omitempty"` // Child chunks

	// Structural metadata
	Section    string `json:"section,omitempty"`    // e.g., "Professional Summary", "Experience"
	Subsection string `json:"subsection,omitempty"` // e.g., specific job, skill category
	ChunkType  string `json:"chunk_type"`           // e.g., "sentence", "paragraph", "section", "parent"

	// Position and context
	StartPos   int `json:"start_pos"`   // Character position in original document
	EndPos     int `json:"end_pos"`     // End character position
	ChunkIndex int `json:"chunk_index"` // Sequential index in document

	// Semantic metadata
	Keywords   []string               `json:"keywords,omitempty"`   // Extracted keywords
	Metadata   map[string]interface{} `json:"metadata,omitempty"`   // Flexible metadata
	Confidence float64                `json:"confidence,omitempty"` // Relevance confidence for retrieval
}

// ChunkingStrategy defines different approaches to text chunking.
type ChunkingStrategy string

const (
	FixedSizeStrategy      ChunkingStrategy = "fixed_size"
	SemanticStrategy       ChunkingStrategy = "semantic"
	StructuralStrategy     ChunkingStrategy = "structural"
	SentenceWindowStrategy ChunkingStrategy = "sentence_window"
	ParentDocumentStrategy ChunkingStrategy = "parent_document"
)

// ChunkingConfig contains parameters for different chunking strategies.
type ChunkingConfig struct {
	Strategy           ChunkingStrategy `json:"strategy"`
	FixedSize          int              `json:"fixed_size,omitempty"`           // For fixed size chunking
	Overlap            int              `json:"overlap,omitempty"`              // Overlap between chunks
	SentenceWindowSize int              `json:"sentence_window_size,omitempty"` // For sentence window strategy
	MinChunkSize       int              `json:"min_chunk_size,omitempty"`       // Minimum chunk size
	MaxChunkSize       int              `json:"max_chunk_size,omitempty"`       // Maximum chunk size
	PreserveParagraphs bool             `json:"preserve_paragraphs,omitempty"`  // Try to keep paragraphs intact
	ExtractKeywords    bool             `json:"extract_keywords,omitempty"`     // Extract keywords from chunks
}
