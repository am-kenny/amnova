package store

import "github.com/alexedwards/scs/sqlite3store"

// Sessions returns a scs.SQLite3Store instance.
func (s *Store) Sessions() *sqlite3store.SQLite3Store {
	return sqlite3store.New(s.db)
}
