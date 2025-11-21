DROP TABLE IF EXISTS products;
DROP TABLE IF EXISTS product_names;
DROP TABLE IF EXISTS manufacturers;

CREATE TABLE product_names (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL UNIQUE
);

CREATE TABLE manufacturers (
  id SERIAL PRIMARY KEY,
  name TEXT NOT NULL UNIQUE
);

CREATE TABLE products (
  id SERIAL PRIMARY KEY,
  product_name_id INTEGER NOT NULL REFERENCES product_names(id) ON DELETE RESTRICT,
  manufacturer_id INTEGER NOT NULL REFERENCES manufacturers(id) ON DELETE RESTRICT,
  warranty_months INTEGER NOT NULL,
  price NUMERIC(10,2) NOT NULL
);

INSERT INTO product_names (name) VALUES
('Холодильник'),
('Стиральная машина'),
('Микроволновка'),
('Электрический чайник'),
('Блендер'),
('Пылесос'),
('Телевизор'),
('Кондиционер'),
('Посудомоечная машина'),
('Кофемашина'),
('Тостер'),
('Миксер'),
('Обогреватель'),
('Утюг'),
('Фен');

INSERT INTO manufacturers (name) VALUES
('Samsung'),
('LG'),
('Bosch'),
('Philips'),
('Panasonic'),
('Electrolux'),
('Whirlpool'),
('Siemens'),
('Xiaomi'),
('Midea'),
('Sharp'),
('Haier'),
('Kenwood'),
('DeLonghi'),
('Braun');

INSERT INTO products (product_name_id, manufacturer_id, warranty_months, price) VALUES
(1, 1, 24, 49999.00),
(2, 2, 24, 34999.50),
(3, 3, 12, 7999.99),
(4, 4, 12, 2999.00),
(5, 5, 12, 5599.00),
(6, 6, 18, 12999.00),
(7, 7, 24, 74999.00),
(8, 8, 24, 39999.00),
(9, 9, 24, 45999.00),
(10, 10, 12, 19999.00),
(11, 11, 6, 1499.00),
(12, 12, 12, 3499.00),
(13, 13, 12, 5499.00),
(14, 14, 24, 3999.00),
(15, 15, 6, 2599.00);