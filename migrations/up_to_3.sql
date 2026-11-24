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

    FOREIGN KEY (ei_id) REFERENCES ei(ei_id) ON DELETE SET NULL,
    FOREIGN KEY (parent_id) REFERENCES product_categories(category_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS product(
    product_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    short_name VARCHAR(20),
    description TEXT,
    category_id INT,

    FOREIGN KEY (category_id) REFERENCES product_categories(category_id) ON DELETE SET NULL
);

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

    FOREIGN KEY (ei_id) REFERENCES ei(ei_id) ON DELETE SET NULL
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

    FOREIGN KEY (ei_id) REFERENCES ei(ei_id) ON DELETE SET NULL,
    FOREIGN KEY (category_id) REFERENCES enum_categories(category_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS product__enum_value(
    product_id INT,
    value_id INT,
    
    PRIMARY KEY (product_id, value_id),
    FOREIGN KEY (product_id) REFERENCES product(product_id) ON DELETE SET NULL,
    FOREIGN KEY (value_id) REFERENCES enum_value(value_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS parameter_type(
    parameter_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    short_name VARCHAR(20),
    ei_id INT,
    parent_id INT,
    sort_order INT,
    parameter_type VARCHAR(20),

    FOREIGN KEY (ei_id) REFERENCES ei(ei_id) ON DELETE SET NULL,
    FOREIGN KEY (parent_id) REFERENCES parameter_type(parameter_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS class_parameter(
    class_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    short_name VARCHAR(20),
    ei_id INT,
    parent_id INT,
    sort_order INT,
    min_value FLOAT,
    max_value FLOAT,
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    parameter_id INT,
    category_id INT,

    FOREIGN KEY (parent_id) REFERENCES class_parameter(class_id) ON DELETE SET NULL,
    FOREIGN KEY (parameter_id) REFERENCES parameter_type(parameter_id) ON DELETE SET NULL,
    FOREIGN KEY (category_id) REFERENCES product_categories(category_id) ON DELETE SET NULL,
    FOREIGN KEY (ei_id) REFERENCES ei(ei_id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS product_parameter_value(
    parameter_id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    int_value INT,
    float_value FLOAT,
    string_value VARCHAR(50),
    date_value TIMESTAMPTZ,
    class_id INT,
    value_id INT,
    product_id INT,

    FOREIGN KEY (class_id) REFERENCES class_parameter(class_id) ON DELETE SET NULL,
    FOREIGN KEY (value_id) REFERENCES enum_value(value_id) ON DELETE SET NULL,
    FOREIGN KEY (product_id) REFERENCES product(product_id) ON DELETE SET NULL
);

