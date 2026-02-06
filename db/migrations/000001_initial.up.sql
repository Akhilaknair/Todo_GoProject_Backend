create extension if not exists "pgcrypto";
begin;


create table if not exists users(
    user_id uuid primary key default gen_random_uuid(),
    name varchar(100)  not null ,
    email varchar(100)  not null ,
    password text not null,
    age int not null,
    created_at timestamp default current_timestamp,
    archived_at timestamptz

    );

create unique index idx_unique_email on users(email) where archived_at is NULL;

create type todo_status as enum('incomplete','complete');

create table todos(
                      todo_id uuid primary key default gen_random_uuid(),
                      title varchar(200) not null,
                      description varchar(500) not null,
                      status todo_status default 'incomplete',
                      created_at timestamp default current_timestamp,
                      deadline timestamp not null,
                      user_id uuid references users(user_id) not null
);


create table if not exists user_session (
    session_id uuid primary key default gen_random_uuid(),
    user_id uuid references users(user_id) NOT NULL,
    created_at timestamp default current_timestamp
    );

commit;






