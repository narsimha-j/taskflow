import 'package:equatable/equatable.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:taskflow/features/tasks/domain/entities/task.dart';
import 'package:taskflow/features/tasks/domain/repositories/task_repository.dart';

// Events
sealed class TaskListEvent extends Equatable {
  const TaskListEvent();

  @override
  List<Object?> get props => [];
}

class TaskListLoadRequested extends TaskListEvent {
  const TaskListLoadRequested({this.status, this.priority});

  final TaskStatus? status;
  final TaskPriority? priority;

  @override
  List<Object?> get props => [status, priority];
}

class TaskListDeleteRequested extends TaskListEvent {
  const TaskListDeleteRequested(this.taskId);

  final String taskId;

  @override
  List<Object?> get props => [taskId];
}

// States
sealed class TaskListState extends Equatable {
  const TaskListState();

  @override
  List<Object?> get props => [];
}

class TaskListInitial extends TaskListState {
  const TaskListInitial();
}

class TaskListLoading extends TaskListState {
  const TaskListLoading();
}

class TaskListLoaded extends TaskListState {
  const TaskListLoaded(this.tasks);

  final List<Task> tasks;

  @override
  List<Object?> get props => [tasks];
}

class TaskListEmpty extends TaskListState {
  const TaskListEmpty();
}

class TaskListError extends TaskListState {
  const TaskListError(this.message);

  final String message;

  @override
  List<Object?> get props => [message];
}

// BLoC
class TaskListBloc extends Bloc<TaskListEvent, TaskListState> {
  TaskListBloc(this._repository) : super(const TaskListInitial()) {
    on<TaskListLoadRequested>(_onLoadRequested);
    on<TaskListDeleteRequested>(_onDeleteRequested);
  }

  final TaskRepository _repository;

  Future<void> _onLoadRequested(
    TaskListLoadRequested event,
    Emitter<TaskListState> emit,
  ) async {
    emit(const TaskListLoading());
    try {
      final tasks = await _repository.getTasks(
        status: event.status,
        priority: event.priority,
      );
      if (tasks.isEmpty) {
        emit(const TaskListEmpty());
      } else {
        emit(TaskListLoaded(tasks));
      }
    } catch (e) {
      emit(TaskListError(e.toString()));
    }
  }

  Future<void> _onDeleteRequested(
    TaskListDeleteRequested event,
    Emitter<TaskListState> emit,
  ) async {
    try {
      await _repository.deleteTask(event.taskId);
      add(const TaskListLoadRequested());
    } catch (e) {
      emit(TaskListError(e.toString()));
    }
  }
}
