library;

import 'dart:io';

import 'package:flutterflow_ai/flutterflow_ai.dart';

Future<void> main(List<String> args) async {
  final options = _parseCliOptions(args);
  try {
    await flutterFlowAI(
      buildEthioWalletCreateFlow,
      apiKey: options.apiKey,
      baseUrl: options.baseUrl,
      projectName: options.projectName,
      projectId: options.projectId,
      findOrCreate: options.findOrCreate,
      allowNewProject: options.allowNewProject,
      dryRun: options.dryRun,
      commitMessage: options.commitMessage,
      validationFilter: _keepValidationError,
    );
  } catch (error) {
    stderr.writeln('Error: ${formatFlutterFlowAIError(error)}');
    exit(1);
  }
}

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
        _printUsage();
        exit(0);
      case '--api-key':
        apiKey = _requireValue(args, ++i, '--api-key');
      case '--base-url':
        baseUrl = _requireValue(args, ++i, '--base-url');
      case '--project-name':
        projectName = _requireValue(args, ++i, '--project-name');
      case '--project-id':
        projectId = _requireValue(args, ++i, '--project-id');
      case '--commit-message':
        commitMessage = _requireValue(args, ++i, '--commit-message');
      case '--find-or-create':
        findOrCreate = true;
      case '--allow-new-project':
        allowNewProject = true;
      case '--dry-run':
        dryRun = true;
      default:
        stderr.writeln('Unknown option: $arg');
        _printUsage();
        exit(64);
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

String _requireValue(List<String> args, int index, String flag) {
  if (index >= args.length) {
    stderr.writeln('Missing value for $flag.');
    _printUsage();
    exit(64);
  }
  return args[index];
}

void _printUsage() {
  stdout.writeln('''
Run the EthioWallet FlutterFlow AI create flow.

Usage:
  dart run dsl/create.dart [options]

Options:
  --api-key <key>           FlutterFlow API key. Defaults to FF_API_KEY.
  --base-url <url>          Override the FlutterFlow API base URL.
  --project-name <name>     Create a new project with this name.
  --project-id <id>         Push into an existing project by ID.
  --find-or-create          Retry by reusing a same-name project before creating.
  --allow-new-project       Bypass the workspace binding guard and create a different project.
  --commit-message <text>   Commit message for the push.
  --dry-run                 Compile and validate without pushing.
  --help, -h                Show this help.
''');
}

bool _keepValidationError(error) =>
    !error.message.contains('config file is not uploaded') &&
    !error.message.contains('config files are not uploaded');

void buildEthioWalletCreateFlow(App app) {
  app.themeColor('primary', 0xFF4B3621);
  app.themeColor('secondary', 0xFFD4A574);
  app.themeColor('tertiary', 0xFFC9A227);
  app.themeColor('alternate', 0xFFE8D7BF);
  app.themeColor('primaryBackground', 0xFFFAF8F5);
  app.themeColor('secondaryBackground', 0xFFFFFFFF);
  app.themeColor('primaryText', 0xFF3E2723);
  app.themeColor('secondaryText', 0xFF7A5A3E);
  app.themeColor('accent1', 0xFFF0E3D0);
  app.themeColor('accent2', 0xFFE6CFA5);
  app.themeColor('accent3', 0xFFD9B675);
  app.themeColor('accent4', 0xFF8D6E63);
  app.themeColor('success', 0xFF54724B);
  app.themeColor('warning', 0xFFC98B2A);
  app.themeColor('error', 0xFF9B3D2E);
  app.themeColor('info', 0xFF7B5E57);
  app.darkMode(enabled: false);
  app.primaryFont('Poppins');
  app.breakpoints(small: 479, medium: 991, large: 1200);

  // API endpoint references (these exist in the project already)
  final createWallet = Endpoint.post(
    'CreateWallet',
    '/api/v1/wallet/create',
    variables: {'address': string},
    body: {'address': '<address>'},
  );

  final importWallet = Endpoint.post(
    'ImportWallet',
    '/api/v1/wallet/import',
    variables: {'address': string},
    body: {'address': '<address>'},
  );

  final getWalletBalance = Endpoint.get(
    'GetWalletBalance',
    '/api/v1/wallet/balance?address=[address]',
    variables: {'address': string},
  );

  final transferTokens = Endpoint.post(
    'TransferTokens',
    '/api/v1/wallet/transfer',
    variables: {
      'from': string,
      'to': string,
      'amount': string,
      'token': string,
    },
    body: {
      'from': '<from>',
      'to': '<to>',
      'amount': '<amount>',
      'token': '<token>',
    },
  );

  final lockWallet = Endpoint.post(
    'LockWallet',
    '/api/v1/wallet/lock',
    variables: {'address': string, 'action': string},
    body: {'address': '<address>', 'action': '<action>'},
  );

  final unlockWallet = Endpoint.post(
    'UnlockWallet',
    '/api/v1/wallet/unlock',
    variables: {'address': string, 'action': string},
    body: {'address': '<address>', 'action': '<action>'},
  );

  final getDailyLimits = Endpoint.get(
    'GetDailyLimits',
    '/api/v1/wallet/limits?address=[address]',
    variables: {'address': string},
  );

  final setDailyLimits = Endpoint.post(
    'SetDailyLimits',
    '/api/v1/wallet/limits/set',
    variables: {'address': string, 'limit': string},
    body: {'address': '<address>', 'limit': '<limit>'},
  );

  final getNetworkStatus = Endpoint.get(
    'GetNetworkStatus',
    '/api/v1/network/status',
  );

  final getHealth = Endpoint.get('GetHealth', '/api/v1/health');
}
