library;

import 'dart:io';
import 'package:flutterflow_ai/flutterflow_ai.dart';

const _dashboardAvatarUrl =
    'https://www.figma.com/api/mcp/asset/977c98b6-a459-4ee3-b110-93fe32da74db';
const _sendAvatarUrl =
    'https://www.figma.com/api/mcp/asset/0aed57ba-ea44-4ad6-9adb-5e09f48d2d6a';
const _receiveAvatarUrl =
    'https://www.figma.com/api/mcp/asset/9cf21757-41cb-4487-a76a-8674b4918f8e';
const _settingsAvatarUrl =
    'https://www.figma.com/api/mcp/asset/9cf21757-41cb-4487-a76a-8674b4918f8e';

Future<void> main(List<String> args) async {
  final options = _parseCliOptions(args);
  try {
    await flutterFlowAI(
      applyPremiumRedesign,
      apiKey: options.apiKey,
      baseUrl: options.baseUrl,
      projectName: options.projectName,
      projectId: options.projectId,
      findOrCreate: options.findOrCreate,
      allowNewProject: options.allowNewProject,
      dryRun: options.dryRun,
      commitMessage: options.commitMessage ?? 'UI/UX Enhancement: Premium Buna Treasury Redesign',
    );
  } catch (error) {
    stderr.writeln('Error: ${formatFlutterFlowAIError(error)}');
    exit(1);
  }
}

void applyPremiumRedesign(App app) {
  // --- Theme Updates ---
  app.primaryFont('Manrope');
  app.themeColor('primary', 0xFF442A22);
  app.themeColor('secondary', 0xFFFFDF9F);
  app.themeColor('tertiary', 0xFFF2EDEA);
  app.themeColor('alternate', 0xFFD4C3BE);
  app.themeColor('primaryBackground', 0xFFFDF8F5);
  app.themeColor('secondaryBackground', 0xFFFFFFFF);
  app.themeColor('primaryText', 0xFF1C1B1A);
  app.themeColor('secondaryText', 0xFF827470);
  app.themeColor('accent1', 0xFFF2EDEA);
  app.themeColor('accent2', 0xFF827470);
  app.themeColor('accent3', 0xFFFFCA98);
  app.themeColor('accent4', 0xFF442A22);
  app.themeColor('success', 0xFF54724B);
  app.themeColor('warning', 0xFFC98B2A);
  app.themeColor('error', 0xFF9B3D2E);
  app.themeColor('info', 0xFF7A5A4B);

}

// --- CLI Parsing Boilerplate ---

final class _CliOptions {
  const _CliOptions({
    this.apiKey,
    this.baseUrl,
    this.projectName,
    this.projectId,
    this.findOrCreate = false,
    this.allowNewProject = false,
    this.dryRun = false,
    this.commitMessage,
  });

  final String? apiKey;
  final String? baseUrl;
  final String? projectName;
  final String? projectId;
  final bool findOrCreate;
  final bool allowNewProject;
  final bool dryRun;
  final String? commitMessage;
}

_CliOptions _parseCliOptions(List<String> args) {
  String? apiKey;
  String? baseUrl;
  String? projectName;
  String? projectId;
  String? commitMessage;
  var findOrCreate = false;
  var allowNewProject = false;
  var dryRun = false;

  for (var i = 0; i < args.length; i++) {
    final arg = args[i];
    switch (arg) {
      case '--help':
      case '-h':
        exit(0);
      case '--api-key':
        apiKey = args[++i];
      case '--base-url':
        baseUrl = args[++i];
      case '--project-name':
        projectName = args[++i];
      case '--project-id':
        projectId = args[++i];
      case '--commit-message':
        commitMessage = args[++i];
      case '--find-or-create':
        findOrCreate = true;
      case '--allow-new-project':
        allowNewProject = true;
      case '--dry-run':
        dryRun = true;
    }
  }

  return _CliOptions(
    apiKey: apiKey,
    baseUrl: baseUrl,
    projectName: projectName,
    projectId: projectId,
    findOrCreate: findOrCreate,
    allowNewProject: allowNewProject,
    dryRun: dryRun,
    commitMessage: commitMessage,
  );
}
