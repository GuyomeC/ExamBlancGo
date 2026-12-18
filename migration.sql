DROP DATABASE examblanc;
CREATE DATABASE IF NOT EXISTS examblanc;
USE examblanc;

CREATE TABLE IF NOT EXISTS athletes (
    id CHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    country VARCHAR(50) NOT NULL,
    age INT NOT NULL
);

CREATE TABLE IF NOT EXISTS judges (
    id CHAR(36) NOT NULL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    password CHAR(64) NOT NULL,
    phone VARCHAR(10) NOT NULL,
    experience_years INT
);

CREATE TABLE IF NOT EXISTS matches (
    id CHAR(36) NOT NULL PRIMARY KEY,
    athlete1_id CHAR(36) NOT NULL,
    athlete2_id CHAR(36) NOT NULL,
    judge_id CHAR(36) NOT NULL,
    date BIGINT NOT NULL,
    score1 INT NOT NULL,
    score2 INT NOT NULL,
    FOREIGN KEY (athlete1_id) REFERENCES athletes(id) ON DELETE CASCADE,
    FOREIGN KEY (athlete2_id) REFERENCES athletes(id) ON DELETE CASCADE,
    FOREIGN KEY (judge_id) REFERENCES judges(id) ON DELETE CASCADE
);
