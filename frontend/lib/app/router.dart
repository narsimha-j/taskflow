import 'package:go_router/go_router.dart';
import 'package:taskflow/features/tasks/presentation/pages/task_list_page.dart';

final appRouter = GoRouter(
  initialLocation: '/',
  routes: [
    GoRoute(
      path: '/',
      builder: (context, state) => const TaskListPage(),
    ),
  ],
);
