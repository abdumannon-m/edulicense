-- +goose Up
-- Link each certificate to the application it was issued for, and store its
-- test center code on its own. Until now the admin found a certificate by
-- rebuilding its address from the school's current name and code, so editing
-- either one lost the certificate and let a second one be issued.
--
-- Additive only: the code running before this migration still reads and writes
-- the table, so the migration can go out before the code that uses it.

ALTER TABLE certificates
	ADD COLUMN application_id uuid REFERENCES test_center_applications(id) ON DELETE SET NULL,
	ADD COLUMN test_center_code text NOT NULL DEFAULT '';

-- Generated numbers have the form EL-SAT-<code>-<year>.
UPDATE certificates
SET test_center_code = substring(verification_id FROM '^EL-SAT-(.*)-[0-9]{4}$')
WHERE verification_id ~ '^EL-SAT-.*-[0-9]{4}$';

-- Generated addresses end in "-sat-center-<code>-<first block of the
-- application id>". Where an application already has several certificates,
-- link only the newest; the others keep working at their own addresses.
WITH matches AS (
	SELECT c.id AS certificate_id,
		a.id AS application_id,
		row_number() OVER (PARTITION BY a.id ORDER BY c.created_at DESC, c.id DESC) AS rank
	FROM certificates c
	JOIN test_center_applications a
		ON c.slug LIKE ('%-sat-center-%-' || split_part(a.id::text, '-', 1))
)
UPDATE certificates c
SET application_id = m.application_id
FROM matches m
WHERE c.id = m.certificate_id
	AND m.rank = 1;

CREATE UNIQUE INDEX certificates_application_id_key ON certificates(application_id)
	WHERE application_id IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS certificates_application_id_key;
ALTER TABLE certificates
	DROP COLUMN IF EXISTS test_center_code,
	DROP COLUMN IF EXISTS application_id;
