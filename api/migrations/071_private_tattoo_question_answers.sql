ALTER TABLE booking_requests ADD COLUMN tattoo_answers_cipher bytea
 CHECK (tattoo_answers_cipher IS NULL OR kind='custom');
