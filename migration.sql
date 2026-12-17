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
    name VARCHAR(50) NOT NULL,
    password VARCHAR(50) NOT NULL,
    phone VARCHAR(10) NOT NULL,
    experience_years INT
);
