package openapi

// Config is the openapi plugin's YAML block plus the keys the loader injects.
type Config struct {
	DTOsDirectory      string `json:"dtos_directory"`
	PaginationLimit    int    `json:"pagination_limit"`
	MaxPaginationLimit int    `json:"max_pagination_limit"`
	Title              string `json:"title"`
	Version            string `json:"version"`
	Description        string `json:"description"`
	// HideOnProduction hides the endpoints when the host runs in production.
	HideOnProduction bool `json:"hide_on_production"`
	// Environment overrides the host's server.environment.
	Environment string `json:"environment"`
}

func (c *Config) SetDefaults() {
	*c = Config{
		Title:            "GoREST API",
		Version:          "1.0.0",
		Description:      "Auto-generated REST API with full CRUD operations",
		HideOnProduction: true,
	}
}

func (c *Config) Validate() error { return nil }
