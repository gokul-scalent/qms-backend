-- Reverse the gauge master migration: drop gauge_master, then gauge_id_sequences.
DROP TABLE IF EXISTS gauge_master;
DROP TABLE IF EXISTS gauge_id_sequences;
