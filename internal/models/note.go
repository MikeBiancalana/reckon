// Package models holds the display records the TUI shares between the index
// and its panes.
package models

import "time"

// LinkType is how one note relates to another.
type LinkType string

const (
	LinkTypeReference LinkType = "reference"
	LinkTypeParent    LinkType = "parent"
	LinkTypeChild     LinkType = "child"
	LinkTypeRelated   LinkType = "related"
)

// Note is a note as the panes show it. The index fills only some fields.
type Note struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Slug      string     `json:"slug"`
	FilePath  string     `json:"file_path"`
	Tags      []string   `json:"tags"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Links     []NoteLink `json:"links,omitempty"`
}

// NoteLink is one link between two notes. TargetNoteID is empty while the
// target does not exist.
type NoteLink struct {
	ID           string    `json:"id"`
	SourceNoteID string    `json:"source_note_id"`
	TargetSlug   string    `json:"target_slug"`
	TargetNoteID string    `json:"target_note_id,omitempty"`
	LinkType     LinkType  `json:"link_type"`
	CreatedAt    time.Time `json:"created_at"`
	SourceNote   *Note     `json:"source_note,omitempty"`
	TargetNote   *Note     `json:"target_note,omitempty"`
}
