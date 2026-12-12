-- Health history (plan/33 section 6): the frame's health transitions and a heartbeat every minute, kept 30 days.
-- A gap between two beats is the time atlas was not watching: the report says partial there instead of guessing.
CREATE TABLE health_history (
  at   timestamptz NOT NULL DEFAULT now(),
  kind text        NOT NULL CHECK (kind IN ('health', 'beat')),
  id   text        NOT NULL DEFAULT '',  -- health: the node; beat: empty
  "from" text      NOT NULL DEFAULT '',
  "to"   text      NOT NULL DEFAULT ''
);
CREATE INDEX health_history_at ON health_history (at);
CREATE INDEX health_history_id_at ON health_history (id, at);
