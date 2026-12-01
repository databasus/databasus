package enginetest

import (
	"testing"

	"github.com/jmoiron/sqlx"
)

// noteBody holds the characters a dump escapes inside a string and the client could read as its own:
// a line break, a carriage return and a backslash.
const noteBody = "line one\nline two\r\nback\\slash"

// The trigger and procedure bodies hold several statements, so the dump writes them between
// DELIMITER lines that the restore client has to parse.
func (s MysqlFamilyServer) CreateNotesWithRoutines(t *testing.T) {
	t.Helper()

	s.Execute(t, "DROP PROCEDURE IF EXISTS count_notes")
	s.Execute(t, "DROP TABLE IF EXISTS notes")
	s.Execute(t, `
		CREATE TABLE notes (
			id          INT AUTO_INCREMENT PRIMARY KEY,
			body        TEXT NOT NULL,
			body_length INT NOT NULL DEFAULT 0
		)`)
	s.Execute(t, `
		CREATE TRIGGER notes_body_length BEFORE INSERT ON notes FOR EACH ROW
		BEGIN
			DECLARE measured_length INT;
			SET measured_length = CHAR_LENGTH(NEW.body);
			SET NEW.body_length = measured_length;
		END`)
	s.Execute(t, `
		CREATE PROCEDURE count_notes()
		BEGIN
			DECLARE note_count INT;
			SELECT COUNT(*) INTO note_count FROM notes;
			SELECT note_count;
		END`)

	_, err := s.Admin.ExecContext(t.Context(), "INSERT INTO notes (body) VALUES (?)", noteBody)
	if err != nil {
		t.Fatalf("insert the note: %v", err)
	}

	s.CleanUp(t, "DROP PROCEDURE IF EXISTS count_notes")
	s.CleanUp(t, "DROP TABLE IF EXISTS notes")
}

func VerifyNotesWithRoutinesRestored(t *testing.T, restoredDB *sqlx.DB) {
	t.Helper()

	var restoredBody string

	err := restoredDB.GetContext(t.Context(), &restoredBody, "SELECT body FROM notes WHERE id = 1")
	if err != nil {
		t.Fatalf("read the restored note: %v", err)
	}

	if restoredBody != noteBody {
		t.Errorf("the restored note body is %q, the source body is %q", restoredBody, noteBody)
	}

	var noteCount int

	err = restoredDB.QueryRowxContext(t.Context(), "CALL count_notes()").Scan(&noteCount)
	if err != nil {
		t.Fatalf("call the restored count_notes: %v", err)
	}

	if noteCount != 1 {
		t.Errorf("the restored count_notes returns %d, the restored table holds 1 note", noteCount)
	}

	_, err = restoredDB.ExecContext(t.Context(), "INSERT INTO notes (body) VALUES ('four')")
	if err != nil {
		t.Fatalf("insert a note into the restored table: %v", err)
	}

	var insertedBodyLength int

	err = restoredDB.GetContext(t.Context(), &insertedBodyLength, "SELECT body_length FROM notes WHERE body = 'four'")
	if err != nil {
		t.Fatalf("read the inserted note: %v", err)
	}

	if insertedBodyLength != len("four") {
		t.Errorf("the restored trigger set body_length to %d for a body of length %d", insertedBodyLength, len("four"))
	}
}
