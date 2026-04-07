import 'package:flutter/material.dart';
import 'package:taskflow/app/app.dart';
import 'package:taskflow/app/di.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  configureDependencies();
  runApp(const TaskFlowApp());
}
