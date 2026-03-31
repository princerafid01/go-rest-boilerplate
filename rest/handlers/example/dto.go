package example

// ── Request DTOs ──────────────────────────────────────────────────────────────

type CreateRequest struct {
	Name string `json:"name"`
}

type UpdateRequest struct {
	Name string `json:"name"`
}
