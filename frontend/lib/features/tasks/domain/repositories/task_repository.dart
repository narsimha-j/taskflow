import 'package:taskflow/features/tasks/domain/entities/task.dart';

abstract class TaskRepository {
  Future<List<Task>> getTasks({
    TaskStatus? status,
    TaskPriority? priority,
    String? projectId,
    int page = 1,
    int limit = 20,
  });

  Future<Task> getTaskById(String id);
  Future<Task> createTask(Task task);
  Future<Task> updateTask(Task task);
  Future<void> deleteTask(String id);
}
