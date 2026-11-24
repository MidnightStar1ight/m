ALTER TABLE product_categories
ADD COLUMN IF NOT EXISTS sort_order INT;

CREATE TABLE IF NOT EXISTS enum_categories(
    category_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    short_name VARCHAR(20),
    ei_id INT,
    parent_id INT,
    sort_order INT,
    enum_type VARCHAR(20),

    FOREIGN KEY (ei_id) REFERENCES ei(ei_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE,
    FOREIGN KEY (parent_id) REFERENCES enum_categories(category_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE
);

CREATE TABLE IF NOT EXISTS enum_value(
    value_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    string_value VARCHAR(20),
    image_value TEXT,
    int_value INT,
    float_value FLOAT,
    sort_order INT,
    times_selected INT DEFAULT 0,
    category_id INT,
    ei_id INT,

    FOREIGN KEY (ei_id) REFERENCES ei(ei_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE,
    FOREIGN KEY (category_id) REFERENCES enum_categories(category_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE
);

CREATE TABLE IF NOT EXISTS product__enum_value(
    product_id INT,
    value_id INT,
    
    PRIMARY KEY (product_id, value_id),
    FOREIGN KEY (product_id) REFERENCES product(product_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE,
    FOREIGN KEY (value_id) REFERENCES enum_value(value_id)
        ON DELETE SET NULL
        DEFERRABLE INITIALLY IMMEDIATE
);

