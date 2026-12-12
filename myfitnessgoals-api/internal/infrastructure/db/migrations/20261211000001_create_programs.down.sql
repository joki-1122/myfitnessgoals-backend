DROP INDEX IF EXISTS idx_routines_program_id;
ALTER TABLE public.routines DROP COLUMN IF EXISTS program_id;

DROP INDEX IF EXISTS idx_program_routines_routine_id;
DROP INDEX IF EXISTS idx_program_routines_program_id;
DROP TABLE IF EXISTS public.program_routines;

DROP INDEX IF EXISTS idx_programs_user_id;
DROP INDEX IF EXISTS idx_programs_created_by;
DROP TABLE IF EXISTS public.programs;
