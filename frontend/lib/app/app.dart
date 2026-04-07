import 'package:flutter/material.dart';
import 'package:taskflow/app/router.dart';
import 'package:taskflow/app/theme.dart';

class TaskFlowApp extends StatelessWidget {
  const TaskFlowApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: 'TaskFlow',
      theme: TaskFlowTheme.light,
      darkTheme: TaskFlowTheme.dark,
      routerConfig: appRouter,
      debugShowCheckedModeBanner: false,
    );
  }
}
