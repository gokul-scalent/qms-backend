CREATE TABLE IF NOT EXISTS `gauge_maintenance_plans` (
    `id` INT UNSIGNED NOT NULL AUTO_INCREMENT
        COMMENT 'Primary key; auto-incrementing maintenance plan ID',

    `uuid` CHAR(36) NOT NULL DEFAULT (UUID())
        COMMENT 'Unique UUID for external identification of the maintenance plan',

    `gauge_id` INT UNSIGNED NOT NULL
        COMMENT 'Foreign key referencing guage_master.id; identifies the gauge associated with this maintenance plan',

    `frequency` ENUM(
        'DAILY',
        'WEEKLY',
        'MONTHLY',
        'QUARTERLY',
        'HALF_YEARLY',
        'YEARLY'
    ) NOT NULL
        COMMENT 'Frequency at which maintenance must be performed',

    `by_internal` INT UNSIGNED NOT NULL DEFAULT 0
        COMMENT 'Indicates internal maintenance assignment; 1 for enabled and 0 for disabled',

    `by_external` INT UNSIGNED NOT NULL DEFAULT 0
        COMMENT 'Indicates external maintenance assignment; 1 for enabled and 0 for disabled',

    `checksheet_path` TEXT DEFAULT NULL
        COMMENT 'File path or storage location of the maintenance checksheet used for internal maintenance',

    `remark` VARCHAR(500) DEFAULT NULL
        COMMENT 'Additional remarks or instructions related to the maintenance plan',

    `last_maintenance_date` DATE DEFAULT NULL
        COMMENT 'Date on which the most recent maintenance activity was completed',

    `created_by` INT UNSIGNED DEFAULT NULL
        COMMENT 'Foreign key referencing the user who created the maintenance plan',

    `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        COMMENT 'Date and time when the maintenance plan was created',

    `updated_at` DATETIME DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP
        COMMENT 'Date and time when the maintenance plan was last updated',

    `deleted_at` DATETIME DEFAULT NULL
        COMMENT 'Soft deletion timestamp; NULL indicates that the maintenance plan is active',

    PRIMARY KEY (`id`),

    UNIQUE KEY `uk_gauge_maintenance_plans_uuid` (`uuid`),

    KEY `idx_gauge_maintenance_plans_gauge_id` (`gauge_id`),
    KEY `idx_gauge_maintenance_plans_created_by` (`created_by`),

    CONSTRAINT `fk_gauge_maintenance_plans_gauge`
        FOREIGN KEY (`gauge_id`)
        REFERENCES `guage_master` (`id`),

    CONSTRAINT `fk_gauge_maintenance_plans_created_by`
        FOREIGN KEY (`created_by`)
        REFERENCES `users` (`id`),

    CONSTRAINT `chk_gauge_maintenance_internal_external`
        CHECK (`by_internal` + `by_external` >= 1)

) ENGINE=InnoDB
  DEFAULT CHARSET=utf8mb4
  COLLATE=utf8mb4_unicode_ci
  COMMENT='Maintenance plans defining the maintenance frequency, execution method, and checksheet for registered gauges';