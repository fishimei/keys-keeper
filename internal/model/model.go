package model

type Platform struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Note      string `json:"note"`
	Color     string `json:"color"`
	CreatedAt string `json:"createdAt"`
	Available int    `json:"available"`
	Taken     int    `json:"taken"`
	Total     int    `json:"total"`
}

type TakeResult struct {
	BatchID int64    `json:"batchId"`
	Count   int      `json:"count"`
	Format  string   `json:"format"`
	Keys    []string `json:"keys"`
	Text    string   `json:"text"`
}

type ImportResult struct {
	Added            int `json:"added"`
	SkippedDuplicate int `json:"skippedDuplicate"`
	Invalid          int `json:"invalid"`
}

type Me struct {
	LoggedIn       bool   `json:"loggedIn"`
	APIKeyEnabled  bool   `json:"apiKeyEnabled"`
	APIKeyPrefix   string `json:"apiKeyPrefix,omitempty"`
	APIKeyCreated  string `json:"apiKeyCreatedAt,omitempty"`
}

type APIKeyResult struct {
	Key       string `json:"key"`
	Prefix    string `json:"prefix"`
	CreatedAt string `json:"createdAt"`
}

type Stats struct {
	Platforms         []PlatformStat `json:"platforms"`
	TakenLast7Days    int            `json:"takenLast7Days"`
	LowStockThreshold int            `json:"lowStockThreshold"`
	LowStock          []PlatformStat `json:"lowStock"`
}

type PlatformStat struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Available int    `json:"available"`
	Taken     int    `json:"taken"`
	Total     int    `json:"total"`
	Color     string `json:"color,omitempty"`
}

// TakeBatch is one consume log entry (keys masked by default).
type TakeBatch struct {
	ID           int64    `json:"id"`
	PlatformID   int64    `json:"platformId"`
	PlatformName string   `json:"platformName"`
	Count        int      `json:"count"`
	Format       string   `json:"format"`
	Via          string   `json:"via"`
	CreatedAt    string   `json:"createdAt"`
	KeysMasked   []string `json:"keysMasked,omitempty"`
}
