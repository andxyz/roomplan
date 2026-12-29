package store

import (
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/andxyz/roomplan/internal/plan"
	"github.com/andxyz/roomplan/internal/solver"
)

//go:embed schema.sql
var schema string

var migrations = []string{schema} // PRAGMA user_version counts the migrations that a file has

type Store struct {
	db *sql.DB
}

type Outcome struct {
	ID            int64          `json:"id"`
	Month         string         `json:"month"`
	Name          string         `json:"name"`
	Seed          string         `json:"seed"`
	SolverVersion int            `json:"solver_version"`
	SavedAt       string         `json:"saved_at"`
	Hotels        []solver.Hotel `json:"hotels"`
}

type PairCount struct {
	Students [2]string `json:"students"`
	Times    int       `json:"times"`
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("history store %s: %w", path, err)
	}
	return &Store{db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func migrate(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version >= len(migrations) {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, migration := range migrations[version:] {
		if _, err := tx.Exec(migration); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", len(migrations))); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SaveOutcome(p *plan.Plan, hotels []solver.Hotel) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	insert := func(query string, args ...any) (id int64) { // does nothing after the first error
		if err == nil {
			err = tx.QueryRow(query, args...).Scan(&id)
		}
		return id
	}

	outcomeID := insert(`
		INSERT INTO outcome (plan_month, plan_name, seed, solver_version, saved_at) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (plan_month, plan_name) DO UPDATE
		SET seed = excluded.seed, solver_version = excluded.solver_version, saved_at = excluded.saved_at
		RETURNING id`,
		p.Month, p.Name, p.Seed, solver.Version, time.Now().UTC().Format(time.RFC3339))
	if err == nil {
		_, err = tx.Exec("DELETE FROM hotel WHERE outcome_id = ?", outcomeID)
	}
	for i, h := range hotels {
		hotelID := insert("INSERT INTO hotel (outcome_id, position, name) VALUES (?, ?, ?) RETURNING id", outcomeID, i+1, h.Name)
		for _, r := range h.Rooms {
			roomID := insert("INSERT INTO room (hotel_id, position, size) VALUES (?, ?, ?) RETURNING id", hotelID, r.Position, r.Size)
			for _, name := range r.Students {
				studentID := insert(`
					INSERT INTO student (name, name_key) VALUES (?, ?)
					ON CONFLICT (name_key) DO UPDATE SET name = excluded.name
					RETURNING id`,
					name, plan.NameKey(name))
				insert("INSERT INTO room_student (room_id, student_id) VALUES (?, ?) RETURNING room_id", roomID, studentID)
			}
		}
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Outcomes() ([]Outcome, error) {
	rows, err := s.db.Query(`
		SELECT o.id, o.plan_month, o.plan_name, o.seed, o.solver_version, o.saved_at,
		       h.position, h.name, r.position, r.size, s.name
		FROM outcome o
		JOIN hotel h ON h.outcome_id = o.id
		JOIN room r ON r.hotel_id = h.id
		LEFT JOIN room_student rs ON rs.room_id = r.id
		LEFT JOIN student s ON s.id = rs.student_id
		ORDER BY o.plan_month, o.id, h.position, r.position, s.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	outcomes := []Outcome{}
	for rows.Next() {
		var o Outcome
		var hotelPosition int
		var hotel solver.Hotel
		room := solver.Room{Students: []string{}}
		var student sql.NullString // NULL for an empty room
		if err := rows.Scan(&o.ID, &o.Month, &o.Name, &o.Seed, &o.SolverVersion, &o.SavedAt,
			&hotelPosition, &hotel.Name, &room.Position, &room.Size, &student); err != nil {
			return nil, err
		}
		if len(outcomes) == 0 || outcomes[len(outcomes)-1].ID != o.ID {
			outcomes = append(outcomes, o)
		}
		hotels := &outcomes[len(outcomes)-1].Hotels
		if len(*hotels) < hotelPosition {
			*hotels = append(*hotels, hotel)
		}
		rooms := &(*hotels)[hotelPosition-1].Rooms
		if len(*rooms) < room.Position {
			*rooms = append(*rooms, room)
		}
		if student.Valid {
			students := &(*rooms)[room.Position-1].Students
			*students = append(*students, student.String)
		}
	}
	return outcomes, rows.Err()
}

func (s *Store) PairCounts(exceptMonth, exceptName string) ([]PairCount, error) {
	rows, err := s.db.Query(`
		SELECT min(a.name, b.name) AS first, max(a.name, b.name) AS second, SUM(pc.times) AS times
		FROM pair_count pc
		JOIN outcome o ON o.id = pc.outcome_id
		JOIN student a ON a.id = pc.student_a
		JOIN student b ON b.id = pc.student_b
		WHERE (o.plan_month, o.plan_name) <> (?, ?)
		GROUP BY pc.student_a, pc.student_b
		ORDER BY times DESC, first, second`, exceptMonth, exceptName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pairs := []PairCount{}
	for rows.Next() {
		var pair PairCount
		if err := rows.Scan(&pair.Students[0], &pair.Students[1], &pair.Times); err != nil {
			return nil, err
		}
		pairs = append(pairs, pair)
	}
	return pairs, rows.Err()
}
