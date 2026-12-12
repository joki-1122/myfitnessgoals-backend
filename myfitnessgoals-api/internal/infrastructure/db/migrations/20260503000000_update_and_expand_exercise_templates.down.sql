-- +migrate Down
-- Remove all newly inserted templates
DELETE FROM exercise_templates WHERE created_by IS NULL AND deleted_at IS NULL AND name_en IN (
  '21s Bicep Curl','Ab Scissors','Ab Wheel','Aerobics','Air Bike','Arnold Press (Dumbbell)',
  'Around The World','Assisted Pistol Squats','Back Extension (Hyperextension)',
  'Back Extension (Machine)','Back Extension (Weighted Hyperextension)','Ball Slams',
  'Band Pullaparts','Battle Ropes','Behind the Back Bicep Wrist Curl (Barbell)',
  'Behind the Back Curl (Cable)','Belt Squat (Machine)','Bench Dip','Bench Press (Cable)',
  'Bench Press - Close Grip (Barbell)','Bench Press (Dumbbell)','Bench Press (Smith Machine)',
  'Bench Press - Wide Grip (Barbell)','Bent Over Row (Band)','Bent Over Row (Dumbbell)',
  'Bicep Curl (Cable)','Bicep Curl (Dumbbell)','Bicep Curl (Machine)','Bicep Curl (Suspension)',
  'Bicycle Crunch','Bicycle Crunch Raised Legs','Bird Dog','Boxing','Box Jump',
  'Box Squat (Barbell)','Bulgarian Split Squat','Burpee','Burpee Broad Jumps',
  'Burpee Over the Bar','Butterfly (Pec Deck)','Cable Core Palloff Press','Cable Pull Through',
  'Cable Twist (Down to up)','Cable Twist (Up to down)','Calf Extension (Machine)',
  'Calf Press (Machine)','Chest Dip','Chest Dip (Assisted)','Chest Dip (Weighted)',
  'Chest Fly (Band)','Chest Fly (Dumbbell)','Chest Fly (Machine)','Chest Fly (Suspension)',
  'Chest Press (Band)','Chest Press (Machine)','Chest Supported Incline Row (Dumbbell)',
  'Chest Supported Reverse Fly (Dumbbell)','Chest Supported Y Raise (Dumbbell)',
  'Chin Up','Chin Up (Assisted)','Chin Up (Weighted)','Clamshell','Clap Push Ups',
  'Clean','Clean and Jerk','Clean and Press','Clean Pull','Climbing','Concentration Curl',
  'Cross Body Hammer Curl','Crunch','Crunch (Machine)','Crunch (Weighted)',
  'Curtsy Lunge (Dumbbell)','Cycling','Dead Bug','Dead Hang','Deadlift (Band)',
  'Deadlift (Dumbbell)','Deadlift High Pull','Deadlift (Smith Machine)','Deadlift (Trap bar)',
  'Decline Bench Press (Barbell)','Decline Bench Press (Dumbbell)','Decline Bench Press (Machine)',
  'Decline Bench Press (Smith Machine)','Decline Chest Fly (Dumbbell)','Decline Crunch',
  'Decline Crunch (Weighted)','Decline Push Up','Diamond Push Up','Downward Dog','Drag Curl',
  'Dragon Flag','Dragonfly','Dumbbell Row','Dumbbell Snatch','Dumbbell Squeeze Press',
  'Dumbbell Step Up','Elbow to Knee','Elliptical Trainer','EZ Bar Biceps Curl','Farmers Walk',
  'Feet Up Bench Press (Barbell)','Fire Hydrants','Floor Press (Barbell)','Floor Press (Dumbbell)',
  'Floor Triceps Dip','Flutter Kicks','Frog Jumps','Frog Pumps (Dumbbell)','Front Lever Hold',
  'Front Lever Raise','Front Raise (Band)','Front Raise (Barbell)','Front Raise (Cable)',
  'Front Raise (Dumbbell)','Front Raise (Suspension)','Front Squat','Full Squat',
  'Glute Bridge','Glute Ham Raise','Glute Kickback (Machine)','Glute Kickback on Floor',
  'Goblet Squat','Good Morning (Barbell)','Gorilla Row (Kettlebell)','Hack Squat',
  'Hack Squat (Machine)','Hammer Curl (Band)','Hammer Curl (Cable)','Handstand Hold',
  'Handstand Push Up','Hang Clean','Hanging Knee Raise','Hang Snatch','Heel Taps',
  'Hex Press (Dumbbell)','High Knees','High Knee Skips','HIIT','Hiking',
  'Hip Abduction (Machine)','Hip Adduction (Machine)','Hip Thrust','Hip Thrust (Barbell)',
  'Hip Thrust (Machine)','Hip Thrust (Smith Machine)','Hollow Rock',
  'Incline Bench Press (Barbell)','Incline Bench Press (Smith Machine)',
  'Incline Chest Fly (Dumbbell)','Incline Chest Press (Machine)','Incline Push Ups',
  'Inverted Row','Iso-Lateral Chest Press (Machine)','Iso-Lateral High Row (Machine)',
  'Iso-Lateral Low Row','Iso-Lateral Row (Machine)','Jackknife Sit Up',
  'Jack Knife (Suspension)','JM Press (Barbell)','Jumping Jack','Jumping Lunge',
  'Jump Rope','Jump Shrug','Jump Squat','Kettlebell Around the World','Kettlebell Clean',
  'Kettlebell Curl','Kettlebell Goblet Squat','Kettlebell Halo','Kettlebell High Pull',
  'Kettlebell Shoulder Press','Kettlebell Snatch','Kettlebell Turkish Get Up',
  'Kipping Pull Up','Kneeling Pulldown (band)','Kneeling Push Up','Knee Raise Parallel Bars',
  'Landmine 180','Landmine Row','Landmine Squat and Press','Lateral Band Walks',
  'Lateral Box Jump','Lateral Leg Raises','Lateral Lunge','Lateral Raise (Band)',
  'Lateral Raise (Cable)','Lateral Raise (Machine)','Lateral Squat','Lat Pulldown (Band)',
  'Lat Pulldown - Close Grip (Cable)','Lat Pulldown (Machine)','Leg Extension (Machine)',
  'Leg Press Horizontal (Machine)','Leg Raise Parallel Bars','Low Cable Fly Crossovers',
  'Low Row (Suspension)','L-Sit Hold','Lunge','Lunge (Barbell)','Lunge (Dumbbell)',
  'Lying Knee Raise','Lying Leg Curl (Machine)','Lying Leg Raise','Lying Neck Curls',
  'Lying Neck Curls (Weighted)','Lying Neck Extension','Lying Neck Extension (Weighted)',
  'Meadows Rows (Barbell)','Mountain Climber','Muscle Up','Negative Pull Up',
  'Nordic Hamstrings Curls','Oblique Crunch','One Arm Push Up','Overhead Curl (Cable)',
  'Overhead Dumbbell Lunge','Overhead Plate Raise','Overhead Press (Barbell)',
  'Overhead Press (Dumbbell)','Overhead Press (Smith Machine)','Overhead Squat',
  'Overhead Triceps Extension (Cable)','Partial Glute Bridge (Barbell)','Pause Squat (Barbell)',
  'Pendlay Row (Barbell)','Pendulum Squat (Machine)','Pike Pushup','Pilates',
  'Pinwheel Curl (Dumbbell)','Pistol Squat','Plank Pushup','Plate Curl','Plate Front Raise',
  'Plate Press','Plate Squeeze (Svend Press)','Power Clean','Power Snatch',
  'Preacher Curl (Barbell)','Preacher Curl (Dumbbell)','Preacher Curl (Machine)',
  'Press Under','Pullover (Dumbbell)','Pullover (Machine)','Pull Up (Assisted)',
  'Pull Up (Band)','Pull Up (Weighted)','Push Press','Push Up','Push Up - Close Grip',
  'Push Up (Weighted)','Rack Pull','Rear Delt Reverse Fly (Cable)',
  'Rear Delt Reverse Fly (Dumbbell)','Rear Delt Reverse Fly (Machine)','Rear Kick (Machine)',
  'Renegade Row (Dumbbell)','Reverse Crunch','Reverse Curl (Barbell)','Reverse Curl (Cable)',
  'Reverse Curl (Dumbbell)','Reverse Fly Single Arm (Cable)','Reverse Grip Concentration Curl',
  'Reverse Grip Lat Pulldown (Cable)','Reverse Hyperextension','Reverse Lunge',
  'Reverse Lunge (Barbell)','Reverse Lunge (Dumbbell)','Reverse Plank','Ring Dips',
  'Ring Pull Up','Ring Push Up','Romanian Deadlift (Barbell)','Romanian Deadlift (Dumbbell)',
  'Rope Cable Curl','Rope Straight Arm Pulldown','Rowing Machine','Running',
  'Russian Twist (Bodyweight)','Russian Twist (Weighted)','Scapular Pull Ups',
  'Seated Cable Row - Bar Grip','Seated Cable Row - Bar Wide Grip',
  'Seated Cable Row - V Grip (Cable)','Seated Calf Raise','Seated Chest Flys (Cable)',
  'Seated Dip Machine','Seated Incline Curl (Dumbbell)','Seated Lateral Raise (Dumbbell)',
  'Seated Leg Curl (Machine)','Seated Overhead Press (Barbell)',
  'Seated Overhead Press (Dumbbell)','Seated Palms Up Wrist Curl','Seated Row (Machine)',
  'Seated Shoulder Press (Machine)','Seated Triceps Press','Seated Wrist Extension (Barbell)',
  'Shoulder Press (Machine Plates)','Shoulder Taps','Shrug (Barbell)','Shrug (Cable)',
  'Shrug (Dumbbell)','Shrug (Machine)','Shrug (Smith Machine)','Side Bend',
  'Side Bend (Dumbbell)','Side Plank','Single Arm Cable Crossover','Single Arm Cable Row',
  'Single Arm Curl (Cable)','Single Arm Landmine Press (Barbell)',
  'Single Arm Lateral Raise (Cable)','Single Arm Lat Pulldown',
  'Single Arm Tricep Extension (Dumbbell)','Single Arm Triceps Pushdown (Cable)',
  'Single Leg Extensions','Single Leg Glute Bridge','Single Leg Hip Thrust',
  'Single Leg Hip Thrust (Dumbbell)','Single Leg Press (Machine)',
  'Single Leg Romanian Deadlift (Barbell)','Single Leg Romanian Deadlift (Dumbbell)',
  'Single Leg Standing Calf Raise','Single Leg Standing Calf Raise (Barbell)',
  'Single Leg Standing Calf Raise (Dumbbell)','Single Leg Standing Calf Raise (Machine)',
  'Sissy Squat (Weighted)','Sit Up','Sit Up (Weighted)','Skating','Ski Erg','Skiing',
  'Skullcrusher (Dumbbell)','Sled Pull','Sled Push','Snatch','Snowboarding',
  'Spider Curl (Barbell)','Spider Curl (Dumbbell)','Spiderman','Spinning','Split Jerk',
  'Split Squat (Dumbbell)','Sprints','Squat (Band)','Squat (Bodyweight)','Squat (Dumbbell)',
  'Squat (Machine)','Squat Row','Squat (Smith Machine)','Squat (Suspension)',
  'Stair Machine (Floors)','Stair Machine (Steps)','Standing Cable Glute Kickbacks',
  'Standing Calf Raise (Barbell)','Standing Calf Raise (Dumbbell)',
  'Standing Calf Raise (Machine)','Standing Calf Raise (Smith)','Standing Leg Curls',
  'Standing Military Press (Barbell)','Step Up','Sternum Pull up (Gironda)',
  'Straight Arm Lat Pulldown (Cable)','Straight Leg Deadlift','Stretching','Sumo Deadlift',
  'Sumo Squat','Sumo Squat (Barbell)','Sumo Squat (Dumbbell)','Sumo Squat (Kettlebell)',
  'Superman','Swimming','T Bar Row','Thruster (Barbell)','Thruster (Kettlebell)',
  'Toes to Bar','Toe Touch','Torso Rotation','Treadmill','Triceps Dip',
  'Triceps Dip (Assisted)','Triceps Dip (Weighted)','Triceps Extension (Barbell)',
  'Triceps Extension (Cable)','Triceps Extension (Dumbbell)','Triceps Extension (Machine)',
  'Triceps Extension (Suspension)','Triceps Kickback (Cable)','Triceps Kickback (Dumbbell)',
  'Triceps Pressdown','Triceps Rope Pushdown','Upright Row (Barbell)','Upright Row (Cable)',
  'Upright Row (Dumbbell)','Vertical Traction (Machine)','V Up','Waiter Curl (Dumbbell)',
  'Walking','Walking Lunge (Dumbbell)','Walking Lunge (Sandbag)','Wall Ball','Wall Sit',
  'Warm Up','Wide-Elbow Triceps Press (Dumbbell)','Wide Pull Up','Wrist Roller','Yoga',
  'Zercher Squat','Zottman Curl (Dumbbell)'
);

-- Revert the 23 updated templates back to their original seed values
UPDATE exercise_templates SET name_en='Barbell Bench Press', modality='weight_and_reps', primary_muscle_groups=ARRAY['chest']::text[], secondary_muscle_groups=ARRAY['shoulders','triceps']::text[], equipments=ARRAY['barbell','other']::text[], updated_at=NOW() WHERE name_en='Bench Press (Barbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Incline Dumbbell Press', modality='weight_and_reps', primary_muscle_groups=ARRAY['chest']::text[], secondary_muscle_groups=ARRAY['shoulders','triceps']::text[], equipments=ARRAY['dumbbell','other']::text[], updated_at=NOW() WHERE name_en='Incline Bench Press (Dumbbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Cable Fly', modality='weight_and_reps', primary_muscle_groups=ARRAY['chest']::text[], secondary_muscle_groups=ARRAY['shoulders']::text[], equipments=ARRAY['machine']::text[], updated_at=NOW() WHERE name_en='Cable Fly Crossovers' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Pull-ups', modality='weight_and_reps', primary_muscle_groups=ARRAY['lats']::text[], secondary_muscle_groups=ARRAY['biceps','upper_back']::text[], equipments=ARRAY['other']::text[], updated_at=NOW() WHERE name_en='Pull Up' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Lat Pulldown', modality='weight_and_reps', primary_muscle_groups=ARRAY['lats']::text[], secondary_muscle_groups=ARRAY['biceps','upper_back']::text[], equipments=ARRAY['machine']::text[], updated_at=NOW() WHERE name_en='Lat Pulldown (Cable)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Barbell Row', modality='weight_and_reps', primary_muscle_groups=ARRAY['upper_back','lats']::text[], secondary_muscle_groups=ARRAY['biceps','lower_back']::text[], equipments=ARRAY['barbell']::text[], updated_at=NOW() WHERE name_en='Bent Over Row (Barbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Barbell Squat', modality='weight_and_reps', primary_muscle_groups=ARRAY['quadriceps']::text[], secondary_muscle_groups=ARRAY['glutes','hamstrings','lower_back']::text[], equipments=ARRAY['barbell']::text[], updated_at=NOW() WHERE name_en='Squat (Barbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Leg Press', modality='weight_and_reps', primary_muscle_groups=ARRAY['quadriceps']::text[], secondary_muscle_groups=ARRAY['glutes','hamstrings']::text[], equipments=ARRAY['machine']::text[], updated_at=NOW() WHERE name_en='Leg Press (Machine)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Walking Lunges', modality='weight_and_reps', primary_muscle_groups=ARRAY['quadriceps']::text[], secondary_muscle_groups=ARRAY['glutes','hamstrings']::text[], equipments=ARRAY['dumbbell']::text[], updated_at=NOW() WHERE name_en='Walking Lunge' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Standing Calf Raise', modality='weight_and_reps', primary_muscle_groups=ARRAY['calves']::text[], secondary_muscle_groups=ARRAY[]::text[], equipments=ARRAY['machine']::text[], updated_at=NOW() WHERE name_en='Standing Calf Raise' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Dumbbell Shoulder Press', modality='weight_and_reps', primary_muscle_groups=ARRAY['shoulders']::text[], secondary_muscle_groups=ARRAY['triceps','traps']::text[], equipments=ARRAY['dumbbell']::text[], updated_at=NOW() WHERE name_en='Shoulder Press (Dumbbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Lateral Raises', modality='weight_and_reps', primary_muscle_groups=ARRAY['shoulders']::text[], secondary_muscle_groups=ARRAY[]::text[], equipments=ARRAY['dumbbell']::text[], updated_at=NOW() WHERE name_en='Lateral Raise (Dumbbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Face Pull', modality='weight_and_reps', primary_muscle_groups=ARRAY['shoulders']::text[], secondary_muscle_groups=ARRAY['upper_back','traps']::text[], equipments=ARRAY['machine']::text[], updated_at=NOW() WHERE name_en='Face Pull' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Barbell Bicep Curl', modality='weight_and_reps', primary_muscle_groups=ARRAY['biceps']::text[], secondary_muscle_groups=ARRAY['forearms']::text[], equipments=ARRAY['barbell']::text[], updated_at=NOW() WHERE name_en='Bicep Curl (Barbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Dumbbell Hammer Curl', modality='weight_and_reps', primary_muscle_groups=ARRAY['biceps']::text[], secondary_muscle_groups=ARRAY['forearms']::text[], equipments=ARRAY['dumbbell']::text[], updated_at=NOW() WHERE name_en='Hammer Curl (Dumbbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Tricep Pushdown', modality='weight_and_reps', primary_muscle_groups=ARRAY['triceps']::text[], secondary_muscle_groups=ARRAY['forearms']::text[], equipments=ARRAY['machine']::text[], updated_at=NOW() WHERE name_en='Triceps Pushdown' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Skull Crushers', modality='weight_and_reps', primary_muscle_groups=ARRAY['triceps']::text[], secondary_muscle_groups=ARRAY[]::text[], equipments=ARRAY['barbell','other']::text[], updated_at=NOW() WHERE name_en='Skullcrusher (Barbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Plank', modality='weight_and_reps', primary_muscle_groups=ARRAY['abdominals']::text[], secondary_muscle_groups=ARRAY['lower_back']::text[], equipments=ARRAY['none']::text[], updated_at=NOW() WHERE name_en='Plank' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Hanging Leg Raises', modality='weight_and_reps', primary_muscle_groups=ARRAY['abdominals']::text[], secondary_muscle_groups=ARRAY['forearms']::text[], equipments=ARRAY['other']::text[], updated_at=NOW() WHERE name_en='Hanging Leg Raise' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Cable Crunch', modality='weight_and_reps', primary_muscle_groups=ARRAY['abdominals']::text[], secondary_muscle_groups=ARRAY[]::text[], equipments=ARRAY['machine']::text[], updated_at=NOW() WHERE name_en='Cable Crunch' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Deadlift', modality='weight_and_reps', primary_muscle_groups=ARRAY['hamstrings','lower_back']::text[], secondary_muscle_groups=ARRAY['glutes','upper_back','traps','quadriceps']::text[], equipments=ARRAY['barbell']::text[], updated_at=NOW() WHERE name_en='Deadlift (Barbell)' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='Kettlebell Swing', modality='weight_and_reps', primary_muscle_groups=ARRAY['glutes']::text[], secondary_muscle_groups=ARRAY['hamstrings','lower_back','abdominals']::text[], equipments=ARRAY['kettlebell']::text[], updated_at=NOW() WHERE name_en='Kettlebell Swing' AND created_by IS NULL AND deleted_at IS NULL;
UPDATE exercise_templates SET name_en='TRX Rows', modality='weight_and_reps', primary_muscle_groups=ARRAY['upper_back']::text[], secondary_muscle_groups=ARRAY['biceps','lats']::text[], equipments=ARRAY['suspension']::text[], updated_at=NOW() WHERE name_en='TRX Row' AND created_by IS NULL AND deleted_at IS NULL;
