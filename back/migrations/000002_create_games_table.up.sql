CREATE TABLE games (
    id SERIAL primary key,
    user_id INT NOT NULL REFERENCES users(id),
    name varchar(255) NOT NULL,
    url varchar(255) not null,
    price varchar(255) not null,
    discount int default 0,
    votes_count int default 0,
    rating int default 0,
    created_at timestamp default now()
);