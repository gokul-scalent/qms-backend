ALTER TABLE `departments`
MODIFY COLUMN `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
COMMENT 'Unique UUID for external identification of the department';

ALTER TABLE `document_category_master`
MODIFY COLUMN `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
COMMENT 'Unique UUID for external identification of the document category';

ALTER TABLE `manufacturing_lines`
MODIFY COLUMN `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
COMMENT 'Unique UUID for external identification of the manufacturing line';

ALTER TABLE `plants`
MODIFY COLUMN `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
COMMENT 'Unique UUID for external identification of the plant';

ALTER TABLE `products`
MODIFY COLUMN `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
COMMENT 'Unique UUID for external identification of the product';

ALTER TABLE `business_units`
MODIFY COLUMN `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
COMMENT 'Unique UUID for external identification of the business unit';