# Training

`reasonr-training` is a model module: the training of a product's people, written in ReasonR. A product requires it in `reasonr.yaml`, and its people become trainees; the lessons' runner (the manual driver) fills it, and its screens show who is ready ([training](../04-tools/training.md)).

```yaml
requires:
  github.com/reasonr-lang/reasonr-training: v0.7.11
```

| Bounded context `Training` | What it keeps |
|---|---|
| `Course` | a course of the product's model: its role and its lessons in order, published by the runner |
| `Trainee` | a person taking the lessons: their team, the lessons and the exams passed |
| `Attempt` | an attempt at a lesson or an exam's lesson: passed or not, the mistakes, when |
| `Exam` | a course's questions, which the model makes, and the share of right answers that passes |
| `Sitting` | a trainee's sitting of an exam's questions, graded when finished |

| Screen | For |
|---|---|
| `MyTraining` | a trainee: the lessons and the exams passed, the sittings, the attempts |
| `Exams`, `ExamScreen`, `SittingScreen` | a trainee: an exam's questions, a sitting answered and finished |
| `TeamTraining`, `TraineeTraining` | a manager: each trainee's lessons and exams |
| `Courses` | the product's courses and their lessons |

The role `trainingAdmin` manages; the role `trainer` is the runner, which publishes the courses and their exams and records the attempts. A trainee is ready for a course when its lessons are passed as an exam and its questions too.
