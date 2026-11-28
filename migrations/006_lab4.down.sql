BEGIN;

-- Только объекты миграции 006; данные существующего каталога не затрагиваются.
DROP FUNCTION find_ho_by_class(INTEGER, BOOLEAN);
DROP FUNCTION set_ho_actor(INTEGER, INTEGER, INTEGER);
DROP FUNCTION ins_ho(INTEGER, TEXT, TIMESTAMPTZ);
DROP FUNCTION add_role_to_ho_class(INTEGER, TEXT);
DROP FUNCTION ins_ho_class(TEXT, INTEGER);

-- Индексы, identity-последовательности и триггеры удаляются вместе с таблицами.
-- Без CASCADE: неожиданные внешние зависимости должны остановить откат.
DROP TABLE ho_role_assignment;
DROP TABLE ho;
DROP TABLE ho_class_role;
DROP TABLE shd;
DROP TABLE shd_categories;
DROP TABLE ho_categories;

DROP FUNCTION lab4_guard_ho_assignment();
DROP FUNCTION lab4_create_ho_assignments();
DROP FUNCTION lab4_guard_ho_class_role();
DROP FUNCTION lab4_guard_ho();
DROP FUNCTION lab4_lock_ho_category(INTEGER);
DROP FUNCTION lab4_check_category_tree();
DROP FUNCTION lab4_lock_category_tree();

COMMIT;
