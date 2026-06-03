// Package context contains portable context-provider contracts shared by
// plugin implementations, plugin runtimes, CLIs, and agent runtimes.
//
// This module owns the wire/data model: provider specs, request fields that are
// not tied to one runtime, and structured context blocks. Runtime-specific
// materialization, diffing, event recording, and evidence integration belong in
// the host runtime, for example fluxplane-core/runtime/context.
package context

import (
	"fmt"
	"strings"

	"github.com/fluxplane/fluxplane-policy"
)

// ProviderName identifies a context provider.
type ProviderName string

// ProviderRef identifies a provider by name.
type ProviderRef struct {
	Name ProviderName `json:"name"`
}

// BlockKind describes the shape or purpose of a context block.
type BlockKind string

const (
	BlockText      BlockKind = "text"
	BlockReference BlockKind = "reference"
	BlockData      BlockKind = "data"
)

// Freshness describes whether a block is static or time-sensitive.
type Freshness string

const (
	FreshnessStatic  Freshness = "static"
	FreshnessDynamic Freshness = "dynamic"
)

// Placement describes where a context block should be rendered in the
// provider-visible request.
type Placement string

const (
	PlacementUser      Placement = "user_context"
	PlacementSystem    Placement = "system_context"
	PlacementDeveloper Placement = "developer_context"
)

// NormalizePlacement returns the default provider-visible placement.
func NormalizePlacement(placement Placement) Placement {
	switch placement {
	case PlacementSystem, PlacementDeveloper:
		return placement
	default:
		return PlacementUser
	}
}

// RenderReason describes why context is being materialized.
type RenderReason string

const (
	RenderInitial      RenderReason = "initial"
	RenderTurn         RenderReason = "turn"
	RenderToolFollowup RenderReason = "tool_followup"
	RenderContinuation RenderReason = "continuation"
	RenderResume       RenderReason = "resume"
)

// Spec describes a context provider without binding it to an implementation.
type Spec struct {
	Name             ProviderName      `json:"name"`
	Description      string            `json:"description,omitempty"`
	Kinds            []BlockKind       `json:"kinds,omitempty"`
	DefaultPlacement Placement         `json:"default_placement,omitempty"`
	Annotations      map[string]string `json:"annotations,omitempty"`
}

// Validate checks that the context provider spec has a stable identity.
func (s Spec) Validate() error {
	if strings.TrimSpace(string(s.Name)) == "" {
		return fmt.Errorf("context: provider spec name is empty")
	}
	return nil
}

// Request describes the portable portion of one context-building request.
type Request struct {
	ThreadID      string            `json:"thread_id,omitempty"`
	BranchID      string            `json:"branch_id,omitempty"`
	TurnID        string            `json:"turn_id,omitempty"`
	Reason        RenderReason      `json:"reason,omitempty"`
	InputText     string            `json:"input_text,omitempty"`
	RecentContext string            `json:"recent_context,omitempty"`
	Scope         map[string]string `json:"scope,omitempty"`
	BudgetTokens  int               `json:"budget_tokens,omitempty"`
}

// Block is one structured context contribution.
type Block struct {
	ID          string             `json:"id,omitempty"`
	Provider    ProviderName       `json:"provider,omitempty"`
	Kind        BlockKind          `json:"kind,omitempty"`
	Placement   Placement          `json:"placement,omitempty"`
	Title       string             `json:"title,omitempty"`
	Content     string             `json:"content,omitempty"`
	URI         string             `json:"uri,omitempty"`
	Source      *Source            `json:"source,omitempty"`
	MediaType   string             `json:"media_type,omitempty"`
	Priority    int                `json:"priority,omitempty"`
	Tokens      int                `json:"tokens,omitempty"`
	Sensitivity policy.Sensitivity `json:"sensitivity,omitempty"`
	Freshness   Freshness          `json:"freshness,omitempty"`
	Metadata    map[string]string  `json:"metadata,omitempty"`
}

type Source struct {
	Plugin   string `json:"plugin,omitempty"`
	Instance string `json:"instance,omitempty"`
}
