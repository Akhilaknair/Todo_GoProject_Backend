alter table if exists todos
    add column if not exists updated_at timestamptz default null;