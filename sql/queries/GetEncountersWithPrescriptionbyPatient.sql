-- name: GetEncountersWithPrescriptionsByPatient :many
SELECT 
    e.id as encounter_id,
    e.patient_id,
    e.clinician_id,
    e.clinician_role,
    e.notes,
    e.created_at as encounter_created_at,
    e.updated_at as encounter_updated_at,
    p.id as prescription_id,
    p.drug_name,
    p.dosage,
    p.frequency,
    p.duration,
    p.created_by,
    u.email as created_by_email,
    u.role as created_by_role,
    p.created_at as prescription_created_at,
    p.updated_at as prescription_updated_at
FROM encounters e
LEFT JOIN prescriptions p ON e.id = p.encounter_id
LEFT JOIN users u ON p.created_by = u.id
WHERE e.patient_id = $1
ORDER BY e.created_at DESC;
