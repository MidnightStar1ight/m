CREATE TABLE IF NOT EXISTS ei(
    ei_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(20) NOT NULL,
    short_name VARCHAR(20)
);

CREATE TABLE IF NOT EXISTS product_categories(
    category_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    short_name VARCHAR(20),
    ei_id INT,
    parent_id INT,

    FOREIGN KEY (ei_id) REFERENCES ei(ei_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE,
    FOREIGN KEY (parent_id) REFERENCES product_categories(category_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE
);

CREATE TABLE IF NOT EXISTS product(
    product_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    short_name VARCHAR(20),
    description TEXT,
    category_id INT,

    FOREIGN KEY (category_id) REFERENCES product_categories(category_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE
);