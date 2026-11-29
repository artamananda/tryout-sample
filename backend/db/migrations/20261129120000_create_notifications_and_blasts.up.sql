-- Blast: pesan dari admin ke banyak peserta, lewat notifikasi web dan/atau email.
CREATE TABLE IF NOT EXISTS blasts (
    blast_id      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title         VARCHAR(150) NOT NULL,
    message       TEXT         NOT NULL,
    link_url      TEXT         NOT NULL DEFAULT '',
    link_label    VARCHAR(60)  NOT NULL DEFAULT '',
    email_subject VARCHAR(150) NOT NULL DEFAULT '',
    channels      TEXT[]       NOT NULL,
    -- all = semua peserta; program = peserta satu program (opsional: paket tertentu)
    audience      VARCHAR(20)  NOT NULL,
    program_id    UUID REFERENCES programs (program_id) ON DELETE SET NULL,
    package_codes TEXT[]       NOT NULL DEFAULT '{}',
    status        VARCHAR(20)  NOT NULL DEFAULT 'SENDING',
    recipients    INTEGER      NOT NULL DEFAULT 0,
    web_sent      INTEGER      NOT NULL DEFAULT 0,
    email_sent    INTEGER      NOT NULL DEFAULT 0,
    email_failed  INTEGER      NOT NULL DEFAULT 0,
    created_by    UUID REFERENCES users (user_id) ON DELETE SET NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    finished_at   TIMESTAMPTZ,
    CHECK (audience IN ('all', 'program')),
    CHECK (status IN ('SENDING', 'SENT', 'FAILED'))
);
CREATE INDEX IF NOT EXISTS blasts_created_at_idx ON blasts (created_at DESC);

-- Notifikasi web (ikon lonceng) per peserta.
CREATE TABLE IF NOT EXISTS notifications (
    notification_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID         NOT NULL REFERENCES users (user_id) ON DELETE CASCADE,
    title           VARCHAR(150) NOT NULL,
    body            TEXT         NOT NULL DEFAULT '',
    link_url        TEXT         NOT NULL DEFAULT '',
    category        VARCHAR(20)  NOT NULL DEFAULT 'info',
    blast_id        UUID REFERENCES blasts (blast_id) ON DELETE SET NULL,
    read_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS notifications_user_created_idx ON notifications (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS notifications_user_unread_idx ON notifications (user_id) WHERE read_at IS NULL;
