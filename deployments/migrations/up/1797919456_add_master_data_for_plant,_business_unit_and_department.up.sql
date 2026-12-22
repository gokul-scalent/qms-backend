INSERT INTO `plants` (
    `id`, `uuid`, `plant_name`, `description`,
    `address_line_1`, `address_line_2`,
    `country_id`, `state_id`, `city_id`, `pincode`, `status`
) VALUES
(1, UUID(), 'Halol Plant', 'Halol manufacturing plant',
 'Halol', NULL, 1, 1, 1, NULL, 'ACTIVE'),
(2, UUID(), 'Vasai Plant', 'Vasai manufacturing plant',
 'Vasai', NULL, 1, 2, 2, NULL, 'ACTIVE'),
(3, UUID(), 'Naigaon Plant', 'Naigaon manufacturing plant',
 'Naigaon', NULL, 1, 2, 3, NULL, 'ACTIVE'),
(4, UUID(), 'Chakan Plant', 'Chakan manufacturing plant',
 'Chakan', NULL, 1, 2, 4, NULL, 'ACTIVE');

INSERT INTO `business_units` (
    `id`, `uuid`, `plant_id`, `code`, `name`, `status`
) VALUES
(25, UUID(), 1, '1111', 'EPD India', 'ACTIVE'),
(26, UUID(), 1, '1221', 'GMD-IP India', 'ACTIVE'),
(27, UUID(), 2, '1231', 'GMD-CA India', 'ACTIVE'),
(28, UUID(), 2, 'SAFETY_GLOVES', 'Safety Gloves', 'ACTIVE'),
(29, UUID(), 3, '1211', 'EBU India', 'ACTIVE'),
(30, UUID(), 4, '1311', 'Transformer India', 'ACTIVE'),
(31, UUID(), 4, '1411', 'Busbar India', 'ACTIVE');

INSERT INTO `departments` (
    `id`, `uuid`, `department_name`, `status`
) VALUES
(1, UUID(), 'Production', 'ACTIVE'),
(2, UUID(), 'Quality Assurance', 'ACTIVE'),
(3, UUID(), 'Engineering', 'ACTIVE'),
(4, UUID(), 'Maintenance', 'ACTIVE'),
(5, UUID(), 'Supply Chain Management', 'ACTIVE'),
(6, UUID(), 'Stores', 'ACTIVE'),
(7, UUID(), 'Finance', 'ACTIVE'),
(8, UUID(), 'Human Resources', 'ACTIVE'),
(9, UUID(), 'Environment Health and Safety', 'ACTIVE'),
(10, UUID(), 'Sales', 'ACTIVE'),
(11, UUID(), 'Production Planning and Control', 'ACTIVE'),
(12, UUID(), 'Research and Development', 'ACTIVE');