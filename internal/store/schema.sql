BEGIN;

CREATE TABLE student (
  id INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  name_key TEXT NOT NULL UNIQUE
) STRICT;

CREATE TABLE outcome (
  id INTEGER PRIMARY KEY,
  plan_month TEXT NOT NULL,
  plan_name TEXT NOT NULL,
  seed TEXT NOT NULL,
  solver_version INTEGER NOT NULL,
  saved_at TEXT NOT NULL,
  UNIQUE (plan_month, plan_name)
) STRICT;

CREATE TABLE hotel (
  id INTEGER PRIMARY KEY,
  outcome_id INTEGER NOT NULL REFERENCES outcome (id) ON DELETE CASCADE,
  position INTEGER NOT NULL,
  name TEXT NOT NULL,
  UNIQUE (outcome_id, position)
) STRICT;

CREATE TABLE room (
  id INTEGER PRIMARY KEY,
  hotel_id INTEGER NOT NULL REFERENCES hotel (id) ON DELETE CASCADE,
  position INTEGER NOT NULL,
  size INTEGER NOT NULL,
  UNIQUE (hotel_id, position)
) STRICT;

CREATE TABLE room_student (
  room_id INTEGER NOT NULL REFERENCES room (id) ON DELETE CASCADE,
  student_id INTEGER NOT NULL REFERENCES student (id),
  PRIMARY KEY (room_id, student_id)
) STRICT, WITHOUT ROWID;

CREATE VIEW pair_count AS
SELECT h.outcome_id, a.student_id AS student_a, b.student_id AS student_b, COUNT(*) AS times
FROM room_student a
JOIN room_student b ON b.room_id = a.room_id AND b.student_id > a.student_id
JOIN room r ON r.id = a.room_id
JOIN hotel h ON h.id = r.hotel_id
GROUP BY h.outcome_id, a.student_id, b.student_id;

PRAGMA user_version = 1;

COMMIT;
