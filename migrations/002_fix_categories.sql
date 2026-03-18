
UPDATE categories SET name = 'Продукты' WHERE id = 1;
UPDATE categories SET name = 'Транспорт' WHERE id = 2;
UPDATE categories SET name = 'Рестораны' WHERE id = 3;
UPDATE categories SET name = 'Покупки' WHERE id = 4;
UPDATE categories SET name = 'Развлечения' WHERE id = 5;
UPDATE categories SET name = 'Коммунальные услуги' WHERE id = 6;
UPDATE categories SET name = 'Здоровье' WHERE id = 7;
UPDATE categories SET name = 'Образование' WHERE id = 8;
UPDATE categories SET name = 'Путешествия' WHERE id = 9;
UPDATE categories SET name = 'Жильё' WHERE id = 10;
UPDATE categories SET name = 'Страхование' WHERE id = 11;
UPDATE categories SET name = 'Личный уход' WHERE id = 12;
UPDATE categories SET name = 'Подарки' WHERE id = 13;
UPDATE categories SET name = 'Подписки' WHERE id = 14;
UPDATE categories SET name = 'Прочие расходы' WHERE id = 15;
UPDATE categories SET name = 'Зарплата' WHERE id = 16;
UPDATE categories SET name = 'Фриланс' WHERE id = 17;
UPDATE categories SET name = 'Инвестиции' WHERE id = 18;
UPDATE categories SET name = 'Полученные подарки' WHERE id = 19;
UPDATE categories SET name = 'Возвраты' WHERE id = 20;
UPDATE categories SET name = 'Прочие доходы' WHERE id = 21;

UPDATE transactions SET category_id = (category_id - 21) WHERE category_id > 21 AND category_id <= 42;

UPDATE budgets SET category_id = (category_id - 21) WHERE category_id > 21 AND category_id <= 42;

DELETE FROM categories WHERE id > 21;
