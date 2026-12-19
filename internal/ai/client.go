package ai

// AskClient answers questions about a table of data.
//
// Implementations hide which model or API is behind them, so callers can
// stay independent of any provider and tests can use a fake.
type AskClient interface {
	Ask(table map[string][]string, query string) (string, error)
}
