ALTER TABLE `products`
ADD COLUMN `created_by_id` INT UNSIGNED DEFAULT NULL AFTER `batch_no`,
ADD KEY `idx_products_created_by_id` (`created_by_id`),
ADD CONSTRAINT `fk_products_created_by_id`
    FOREIGN KEY (`created_by_id`)
    REFERENCES `users` (`id`)
    ON DELETE RESTRICT
    ON UPDATE CASCADE;