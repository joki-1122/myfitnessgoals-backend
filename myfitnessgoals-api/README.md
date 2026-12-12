MyFitnessGoals API is a platform designed to connect fitness trainers with their clients, enabling the creation of personalized workout and nutrition plans while tracking client progress in real-time. The API supports seamless communication between trainers and clients, making fitness management more effective and efficient.

Key Features
1. Trainer Management
Trainers can create and manage personalized fitness programs for each client.
Programs cover workout routines, diet plans, and specific fitness goals.
2. Client Progress Tracking
Trainers can monitor client progress, including completed workouts, weight changes, and milestones.
Detailed progress reports provide insights into the client's journey.
3. Goal Setting
Both trainers and clients can set short- and long-term fitness goals.
Progress visualizations help users stay motivated and focused.
4. Nutrition and Workout Plans
Trainers can design custom meal and workout plans tailored to each client’s fitness level, preferences, and goals.
5. Communication Tools
Built-in messaging or notifications enable trainers and clients to provide feedback, motivation, and support in real-time.
6. Progress Analytics
Detailed performance metrics and historical data tracking help trainers and clients assess improvements and make adjustments as needed.

Use Cases
Personal trainers building individualized workout and nutrition plans for their clients.
Fitness enthusiasts tracking progress towards their goals.
Gyms or fitness platforms looking to integrate a scalable solution for fitness management.

Scalability and Flexibility
The MyFitnessGoals API is designed to be flexible and scalable, making it suitable for fitness apps, gyms, or platforms aiming to offer robust features for personal trainers, fitness enthusiasts, or health-focused communities.

Development URL: https://api.example.com/api/v1

## Logging

This service uses the unified logging infrastructure from the `commons/logging` package. All logging is done through the `UnifiedLogger` interface with:

- Context-aware structured logging (InfoContext, WarnContext, ErrorContext, DebugContext)
- OpenTelemetry integration for distributed tracing
- Grafana Loki integration for centralized log aggregation
- Automatic context extraction (request_id, user_id, trace_id)

**See**: [commons/README.md](../commons/README.md) and [specs/47-replace-app-logger/quickstart.md](../specs/47-replace-app-logger/quickstart.md) for comprehensive logging guide.