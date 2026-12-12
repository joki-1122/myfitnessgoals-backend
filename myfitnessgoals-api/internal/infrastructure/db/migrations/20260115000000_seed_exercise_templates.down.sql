-- +migrate Down
-- Remove seeded exercise templates

DELETE FROM exercise_templates
WHERE name IN (
  'Barbell Bench Press',
  'Incline Dumbbell Press',
  'Cable Fly',
  'Pull-ups',
  'Lat Pulldown',
  'Barbell Row',
  'Barbell Squat',
  'Leg Press',
  'Walking Lunges',
  'Standing Calf Raise',
  'Dumbbell Shoulder Press',
  'Lateral Raises',
  'Face Pull',
  'Barbell Bicep Curl',
  'Dumbbell Hammer Curl',
  'Tricep Pushdown',
  'Skull Crushers',
  'Plank',
  'Hanging Leg Raises',
  'Cable Crunch',
  'Deadlift',
  'Kettlebell Swing',
  'TRX Rows'
);
