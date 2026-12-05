package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// В поставляемых CSV квалификация имеет category_id=7. Это свойство набора
// фикстур, а не поиск справочника по имени. SET LOCAL не меняет настройки пула.
const fixtureQualificationCategoryID = 7

func prepareRouteFixtures(ctx context.Context, tx pgx.Tx, routePath, inputPath string) (bool, error) {
	if (routePath == "") != (inputPath == "") {
		return false, fmt.Errorf("tm.csv and operation_input.csv must be supplied together")
	}
	_, err := tx.Exec(ctx, `CREATE TEMP TABLE seed_tm (
		product_id INT NOT NULL, num INT NOT NULL CHECK(num>0),
		operation_category_id INT NOT NULL, profession_category_id INT,
		grc_id INT, qualification_id INT, is_purchase BOOLEAN NOT NULL,
		setup_time NUMERIC(20,6) NOT NULL, run_time NUMERIC(20,6) NOT NULL,
		PRIMARY KEY(product_id,num)
	) ON COMMIT DROP;
	CREATE TEMP TABLE seed_operation_input (
		output_product_id INT NOT NULL, output_num INT NOT NULL,
		input_product_id INT NOT NULL, input_num INT NOT NULL,
		quantity NUMERIC(20,6) NOT NULL CHECK(quantity>0 AND quantity<'Infinity'::numeric),
		for_quantity NUMERIC(20,6) NOT NULL CHECK(for_quantity>0 AND for_quantity<'Infinity'::numeric),
		PRIMARY KEY(output_product_id,output_num,input_product_id,input_num),
		FOREIGN KEY(output_product_id,output_num) REFERENCES seed_tm(product_id,num),
		FOREIGN KEY(input_product_id,input_num) REFERENCES seed_tm(product_id,num)
	) ON COMMIT DROP`)
	if err != nil {
		return false, err
	}
	if routePath == "" {
		return false, nil
	}
	if err := copyCSV(ctx, tx, routePath, "seed_tm"); err != nil {
		return false, err
	}
	if err := copyCSV(ctx, tx, inputPath, "seed_operation_input"); err != nil {
		return false, err
	}
	var invalid bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM seed_tm t LEFT JOIN product p USING(product_id)
		WHERE p.product_id IS NULL OR p.ei_id IS NULL
	)`).Scan(&invalid); err != nil {
		return false, err
	}
	if invalid {
		return false, fmt.Errorf("route references unknown product or product without unit")
	}
	if _, err := tx.Exec(ctx, "SELECT set_config('lab6.qualification_category_id',$1,true)", fmt.Sprint(fixtureQualificationCategoryID)); err != nil {
		return false, err
	}
	return true, nil
}

// Вставка по одному продукту после фиксации всех его внешних входов. Внутренние
// ссылки разрешаются только после вставки всех позиций этого продукта.
func loadProductRoute(ctx context.Context, tx pgx.Tx, id int32) error {
	if _, err := tx.Exec(ctx, `INSERT INTO tm(product_id,num,operation_category_id,
		profession_category_id,grc_id,qualification_id,is_purchase,setup_time,run_time)
		SELECT product_id,num,operation_category_id,profession_category_id,grc_id,
		qualification_id,is_purchase,setup_time,run_time FROM seed_tm
		WHERE product_id=$1 ORDER BY num`, id); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO operation_input(output_tm_id,input_tm_id,quantity,for_quantity)
		SELECT o.tm_id,i.tm_id,e.quantity,e.for_quantity FROM seed_operation_input e
		JOIN tm o ON o.product_id=e.output_product_id AND o.num=e.output_num
		JOIN tm i ON i.product_id=e.input_product_id AND i.num=e.input_num
		WHERE e.output_product_id=$1 ORDER BY e.output_num,e.input_product_id,e.input_num`, id)
	return err
}
