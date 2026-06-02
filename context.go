// Package context contains reusable context-provider contracts.
package context

type Spec struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Kinds       []string `json:"kinds,omitempty"`
}

type Block struct {
	ID       string            `json:"id,omitempty"`
	Kind     string            `json:"kind,omitempty"`
	Title    string            `json:"title,omitempty"`
	Content  string            `json:"content,omitempty"`
	URI      string            `json:"uri,omitempty"`
	Source   *Source           `json:"source,omitempty"`
	Priority int               `json:"priority,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type Source struct {
	Plugin   string `json:"plugin,omitempty"`
	Instance string `json:"instance,omitempty"`
}
