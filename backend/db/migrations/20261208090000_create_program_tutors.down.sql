DROP TABLE IF EXISTS program_tutors;
UPDATE users SET role = 'user' WHERE role = 'tutor';
