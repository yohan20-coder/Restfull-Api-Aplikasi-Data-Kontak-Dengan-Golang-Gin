-- Buat database
CREATE DATABASE IF NOT EXISTS go_restful_api;
USE go_restful_api;

-- Tabel users
CREATE TABLE IF NOT EXISTS users (
    username VARCHAR(100) NOT NULL,
    password VARCHAR(100) NOT NULL,
    name     VARCHAR(100) NOT NULL,
    token    VARCHAR(100),
    PRIMARY KEY (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Tabel contacts
CREATE TABLE IF NOT EXISTS contacts (
    id         INT AUTO_INCREMENT NOT NULL,
    username   VARCHAR(100) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name  VARCHAR(100),
    email      VARCHAR(200),
    phone      VARCHAR(20),
    PRIMARY KEY (id),
    CONSTRAINT fk_contacts_users FOREIGN KEY (username) REFERENCES users(username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- Tabel addresses
CREATE TABLE IF NOT EXISTS addresses (
    id          INT AUTO_INCREMENT NOT NULL,
    contact_id  INT NOT NULL,
    street      VARCHAR(200),
    city        VARCHAR(100),
    province    VARCHAR(100),
    country     VARCHAR(100) NOT NULL,
    postal_code VARCHAR(10),
    PRIMARY KEY (id),
    CONSTRAINT fk_addresses_contacts FOREIGN KEY (contact_id) REFERENCES contacts(id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
