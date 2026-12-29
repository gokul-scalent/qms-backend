ALTER TABLE `manufacturing_lines`
ADD COLUMN `plant_id` INT UNSIGNED NOT NULL AFTER `uuid`,
ADD COLUMN `business_unit_id` INT UNSIGNED NOT NULL AFTER `plant_id`,
ADD KEY `idx_manufacturing_lines_plant_id` (`plant_id`),
ADD KEY `idx_manufacturing_lines_business_unit_id` (`business_unit_id`),
ADD CONSTRAINT `fk_manufacturing_lines_plant`
    FOREIGN KEY (`plant_id`)
    REFERENCES `plants` (`id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT,
ADD CONSTRAINT `fk_manufacturing_lines_business_unit`
    FOREIGN KEY (`business_unit_id`)
    REFERENCES `business_units` (`id`)
    ON DELETE RESTRICT
    ON UPDATE RESTRICT;