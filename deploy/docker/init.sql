CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY,
    language TEXT NOT NULL,
    code TEXT NOT NULL,
    input TEXT,
    status TEXT NOT NULL,
    output TEXT,
    error TEXT,
    duration DOUBLE PRECISION,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    finished_at TIMESTAMP WITH TIME ZONE
);
