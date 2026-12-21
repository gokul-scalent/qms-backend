CREATE TABLE `users` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `first_name` varchar(100) NOT NULL,
  `last_name` varchar(100) DEFAULT NULL,
  `mobile` varchar(10) DEFAULT NULL,
  `email` varchar(100) DEFAULT NULL,
  `password` varchar(255) DEFAULT NULL,
  `is_password_set` enum('YES','NO') NOT NULL DEFAULT 'NO',
  `profile_image_path` varchar(255) DEFAULT NULL,
  `gender` enum('MALE','FEMALE','OTHER') DEFAULT NULL,
  `status` enum('ACTIVE','INACTIVE') DEFAULT 'ACTIVE',
  `last_login_at` datetime DEFAULT NULL,
  `session_token` varchar(255) DEFAULT NULL,
  `created_by_id` int unsigned DEFAULT NULL,
  `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `email` (`email`)
) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `roles` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(60) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `code` varchar(60) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `module` set('CANGE_MGMT','CSR_MGMT','COPQ','DEVIATION_MGMT','SUPPLIER_MGMT','DOCUMENT_MGMT') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'CANGE_MGMT',
  `status` enum('ACTIVE','INACTIVE') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=25 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `user_roles` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `user_id` int unsigned NOT NULL,
  `role_id` int unsigned NOT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_user_id_role_id` (`user_id`,`role_id`),
  KEY `user_roles_fk_1` (`role_id`),
  KEY `user_roles_fk_2` (`user_id`),
  CONSTRAINT `user_roles_fk_1` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`),
  CONSTRAINT `user_roles_fk_2` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=26 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `role_accesses` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `role_id` int unsigned DEFAULT NULL,
  `uri` varchar(100) DEFAULT NULL,
  `method` char(6) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `unique_uri_role_id_method` (`uri`,`role_id`,`method`),
  KEY `role_accesses_fk_1` (`role_id`),
  CONSTRAINT `role_accesses_fk_1` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON UPDATE RESTRICT
) ENGINE=InnoDB AUTO_INCREMENT=9 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;


INSERT INTO `roles` VALUES (1,'Initiator','INITIATOR','CANGE_MGMT,CSR_MGMT,COPQ,DEVIATION_MGMT,SUPPLIER_MGMT,DOCUMENT_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(2,'Feasibility Assessor','FEASIBILITY_ASSESSOR','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(3,'CFT','CFT','CANGE_MGMT,CSR_MGMT,DEVIATION_MGMT,SUPPLIER_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(4,'BU Quality Lead','BU_QUALITY_LEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(5,'SCM Lead','SCM_LEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(6,'PQ Head','PQ_HEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(7,'Engineering Head','ENGINEERING_HEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(8,'SCM Head','SCM_HEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(9,'ME Head','ME_HEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(10,'SQA Head','SQA_HEAD','CANGE_MGMT,SUPPLIER_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(11,'SBU Head','SBU_HEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(12,'PMG Head','PMG_HEAD','CANGE_MGMT,CSR_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(13,'Sales Head','SALES_HEAD','CANGE_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(14,'Regional Sales Manager','REGIONAL_SALES_MANAGER','CANGE_MGMT,CSR_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(15,'PQ Manager','PQ_MANAGER','CSR_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(16,'Plant Quality Head','PLANT_QUALITY_HEAD','DEVIATION_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(17,'Finance Co-ordinator','FINANCE_COORDINATOR','COPQ','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(18,'Plant Head','PLANT_HEAD','COPQ,SUPPLIER_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(19,'Department Head','DEPARTMENT_HEAD','DEVIATION_MGMT,DOCUMENT_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(20,'Trainer','TRAINER','DOCUMENT_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(21,'Process Owner','PROCESS_OWNER','DOCUMENT_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(22,'Calibration Co-ordinator','CALIBRATION_COORDINATOR','DOCUMENT_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(23,'Maintenance Co-ordinator','MAINTENANCE_COORDINATOR','DOCUMENT_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL),(24,'Super Admin','SUPER_ADMIN','CANGE_MGMT,CSR_MGMT,COPQ,DEVIATION_MGMT,SUPPLIER_MGMT,DOCUMENT_MGMT','ACTIVE','2026-12-18 10:41:09',NULL,NULL);

CREATE TABLE `countries` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(50) NOT NULL,
  `status` enum('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `states` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `country_id` int unsigned NOT NULL,
  `name` varchar(50) NOT NULL,
  `status` enum('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `fk_states_country_idx` (`country_id`),
  CONSTRAINT `fk_states_country` FOREIGN KEY (`country_id`) REFERENCES `countries` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `cities` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `country_id` int unsigned NOT NULL,
  `state_id` int unsigned NOT NULL,
  `name` varchar(50) NOT NULL,
  `latitude` decimal(10,7) DEFAULT NULL,
  `longitude` decimal(10,7) DEFAULT NULL,
  `status` enum('ACTIVE','INACTIVE') NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `fk_cities_country_idx` (`country_id`),
  KEY `fk_cities_state_idx` (`state_id`),
  CONSTRAINT `fk_cities_country` FOREIGN KEY (`country_id`) REFERENCES `countries` (`id`),
  CONSTRAINT `fk_cities_state` FOREIGN KEY (`state_id`) REFERENCES `states` (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE  VIEW `casbin_policy` AS 
select 'p' AS `p_type`,
`r`.`code` AS `v0`,
`ra`.`uri` AS `v1`,
`ra`.`method` AS `v2`,
'' AS `v3`,
'' AS `v4`,
'' AS `v5` 
from (`role_accesses` `ra` join `roles` `r` on((`ra`.`role_id` = `r`.`id`)));

INSERT INTO `countries` VALUES (1,'India','ACTIVE','2026-12-18 11:14:44.842',NULL),(2,'Poland','ACTIVE','2026-12-18 11:14:44.842',NULL);

INSERT INTO `states` VALUES (1,1,'Maharashtra','ACTIVE','2026-12-18 11:15:45.578','2026-12-18 11:15:45.578',NULL),(2,1,'Gujarat','ACTIVE','2026-12-18 11:15:45.578','2026-12-18 11:15:45.578',NULL);

INSERT INTO `cities` VALUES (1,1,1,'Halol',NULL,NULL,'ACTIVE','2026-12-18 11:21:34.449','2026-12-18 11:21:34.449'),(2,1,2,'Vasai',NULL,NULL,'ACTIVE','2026-12-18 11:21:34.449','2026-12-18 11:21:34.449'),(3,1,2,'Naigaon',NULL,NULL,'ACTIVE','2026-12-18 11:21:34.449','2026-12-18 11:21:34.449'),(4,1,2,'Chakan',NULL,NULL,'ACTIVE','2026-12-18 11:21:34.449','2026-12-18 11:21:34.449');

INSERT INTO `users` VALUES (1,'Admin',NULL,NULL,'admin@scalent.io','$2a$10$17L2W2sX3ecj3vvkt9AQ4ukL83CBW0jLVe7el6fRyI4wjAfPW3wjK','NO',NULL,NULL,'ACTIVE',NULL,NULL,1,'2026-12-02 11:58:19','2026-12-02 19:06:58',NULL);

INSERT INTO `user_roles` VALUES (1,1,24,'2026-12-02 11:59:43',NULL);

CREATE TABLE `plants` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) NOT NULL,
  `plant_name` varchar(150) NOT NULL,
  `description` text,
  `address_line_1` varchar(255) NOT NULL,
  `address_line_2` varchar(255) DEFAULT NULL,
  `country_id` int unsigned DEFAULT NULL,
  `state_id` int unsigned DEFAULT NULL,
  `city_id` int unsigned DEFAULT NULL,
  `pincode` varchar(20) DEFAULT NULL,
  `status` varchar(20) NOT NULL DEFAULT 'ACTIVE',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_plants_uuid` (`uuid`),
  KEY `idx_plants_status` (`status`),
  KEY `idx_plants_plant_name` (`plant_name`),
  KEY `idx_plants_deleted_at` (`deleted_at`),
  KEY `fk_plants_country_idx` (`country_id`),
  KEY `fk_plants_state_idx` (`state_id`),
  KEY `fk_plants_city_idx` (`city_id`),
  CONSTRAINT `fk_plants_city` FOREIGN KEY (`city_id`) REFERENCES `cities` (`id`),
  CONSTRAINT `fk_plants_country` FOREIGN KEY (`country_id`) REFERENCES `countries` (`id`),
  CONSTRAINT `fk_plants_state` FOREIGN KEY (`state_id`) REFERENCES `states` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `business_units` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) NOT NULL,
  `plant_id` int unsigned NOT NULL,
  `code` varchar(50) DEFAULT NULL,
  `name` varchar(150) NOT NULL,
  `status` varchar(20) NOT NULL DEFAULT 'ACTIVE',
  `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` timestamp NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_business_units_uuid` (`uuid`),
  KEY `idx_business_units_plant_id` (`plant_id`),
  KEY `idx_business_units_code` (`code`),
  KEY `idx_business_units_name` (`name`),
  KEY `idx_business_units_status` (`status`),
  KEY `idx_business_units_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_business_units_plant` FOREIGN KEY (`plant_id`) REFERENCES `plants` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;

CREATE TABLE `products` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) COLLATE utf8mb4_unicode_ci NOT NULL,
  `plant_id` int unsigned NOT NULL,
  `bu_id` int unsigned NOT NULL,
  `product_name` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `product_serial_no` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `part_no` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `product_description` text CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci,
  `status` enum('ACTIVE','INACTIVE') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  `batch_no` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_products_uuid` (`uuid`),
  KEY `idx_products_plant_id` (`plant_id`),
  KEY `idx_products_bu_id` (`bu_id`),
  KEY `idx_products_status` (`status`),
  KEY `idx_products_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_products_bu_id` FOREIGN KEY (`bu_id`) REFERENCES `business_units` (`id`) ON DELETE RESTRICT ON UPDATE CASCADE,
  CONSTRAINT `fk_products_plant_id` FOREIGN KEY (`plant_id`) REFERENCES `plants` (`id`) ON DELETE RESTRICT ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `departments` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) COLLATE utf8mb4_unicode_ci NOT NULL,
  `department_name` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` enum('ACTIVE','INACTIVE') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_departments_uuid` (`uuid`),
  KEY `idx_departments_status` (`status`),
  KEY `idx_departments_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `document_category_master` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) COLLATE utf8mb4_unicode_ci NOT NULL,
  `level` enum('LEVEL_1','LEVEL_2','LEVEL_3','LEVEL_4') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'LEVEL_1',
  `category_name` varchar(150) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` enum('ACTIVE','INACTIVE') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_document_category_uuid` (`uuid`),
  UNIQUE KEY `uk_document_category_level_name` (`level`,`category_name`),
  KEY `idx_document_category_status` (`status`),
  KEY `idx_document_category_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `manufacturing_lines` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) COLLATE utf8mb4_unicode_ci NOT NULL,
  `name` varchar(50) CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` enum('ACTIVE','INACTIVE') CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'ACTIVE',
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_manufacturing_lines_uuid` (`uuid`),
  UNIQUE KEY `uk_manufacturing_lines_name` (`name`),
  KEY `idx_manufacturing_lines_status` (`status`),
  KEY `idx_manufacturing_lines_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `cft_members` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `plant_id` int unsigned NOT NULL,
  `bu_id` int unsigned NOT NULL,
  `user_id` int unsigned NOT NULL,
  `department_id` int unsigned NOT NULL,
  `module` enum('CANGE_MGMT','CSR_MGMT','DOCUMENT_MGMT','DEVIATION_MGMT') COLLATE utf8mb4_unicode_ci NOT NULL,
  `deviation_type` enum('DESIGN','SUPPLIER','RAW_MATERIAL','PROCESS','OTHER') COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  `status` enum('ACTIVE','INACTIVE') COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'ACTIVE',
  `created_by` int unsigned DEFAULT NULL,
  `updated_by` int unsigned DEFAULT NULL,
  `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_cft_members_plant_id` (`plant_id`),
  KEY `idx_cft_members_bu_id` (`bu_id`),
  KEY `idx_cft_members_user_id` (`user_id`),
  KEY `idx_cft_members_department_id` (`department_id`),
  KEY `idx_cft_members_created_by` (`created_by`),
  KEY `idx_cft_members_updated_by` (`updated_by`),
  KEY `idx_cft_members_module` (`module`),
  CONSTRAINT `fk_cft_members_bu` FOREIGN KEY (`bu_id`) REFERENCES `business_units` (`id`),
  CONSTRAINT `fk_cft_members_created_by` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_cft_members_department` FOREIGN KEY (`department_id`) REFERENCES `departments` (`id`),
  CONSTRAINT `fk_cft_members_plant` FOREIGN KEY (`plant_id`) REFERENCES `plants` (`id`),
  CONSTRAINT `fk_cft_members_updated_by` FOREIGN KEY (`updated_by`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_cft_members_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `ppap_master` (
  `id` int unsigned NOT NULL AUTO_INCREMENT,
  `uuid` char(36) COLLATE utf8mb4_unicode_ci NOT NULL,
  `ppap_number` varchar(50) COLLATE utf8mb4_unicode_ci NOT NULL,
  `ppap_purpose` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  `description` text COLLATE utf8mb4_unicode_ci,
  `ppap_level_id` enum('LEVEL_1','LEVEL_2','LEVEL_3','LEVEL_4','LEVEL_5') COLLATE utf8mb4_unicode_ci NOT NULL,
  `ppap_status` enum('OK','NOT_OK') COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` enum('DRAFT','SUBMITTED') COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'DRAFT',
  `created_by` int unsigned NOT NULL,
  `updated_by` int unsigned DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` datetime DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_ppap_master_uuid` (`uuid`),
  UNIQUE KEY `uq_ppap_master_number` (`ppap_number`),
  KEY `idx_ppap_master_created_by` (`created_by`),
  KEY `idx_ppap_master_updated_by` (`updated_by`),
  KEY `idx_ppap_master_status` (`status`),
  KEY `idx_ppap_master_ppap_status` (`ppap_status`),
  CONSTRAINT `fk_ppap_master_created_by` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`),
  CONSTRAINT `fk_ppap_master_updated_by` FOREIGN KEY (`updated_by`) REFERENCES `users` (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;