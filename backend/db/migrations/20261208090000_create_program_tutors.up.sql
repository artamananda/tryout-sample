-- Akun tutor (users.role = 'tutor') dan program yang ia pegang. Tutor bisa melihat
-- pembahasan semua tryout pada program tersebut, kapan saja.
CREATE TABLE IF NOT EXISTS program_tutors (
    program_id  UUID        NOT NULL REFERENCES programs (program_id) ON DELETE CASCADE,
    user_id     UUID        NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (program_id, user_id)
);
CREATE INDEX IF NOT EXISTS program_tutors_user_idx ON program_tutors (user_id);
