import 'package:flutterflow_ai/flutterflow_ai.dart';
import 'package:test/test.dart';

import '../dsl/edit.dart' as app_dsl;

void main() {
  test('EthioWallet edit flow compiles with redesigned wallet pages', () {
    final app = buildApp(app_dsl.applyPremiumRedesign);
    final project = compileApp(app).project;

    final signInPage = findPage(project, name: 'SignInPage');
    final dashboardPage = findPage(project, name: 'DashboardPage');
    final sendPage = findPage(project, name: 'SendPage');
    final receivePage = findPage(project, name: 'ReceivePage');
    final settingsPage = findPage(project, name: 'SettingsPage');

    expect(signInPage, isNotNull);
    expect(dashboardPage, isNotNull);
    expect(sendPage, isNotNull);
    expect(receivePage, isNotNull);
    expect(settingsPage, isNotNull);

    expect(signInPage!.node.type, FFWidgetType.Scaffold);
    expect(dashboardPage!.node.type, FFWidgetType.Scaffold);
    expect(sendPage!.node.type, FFWidgetType.Scaffold);
    expect(receivePage!.node.type, FFWidgetType.Scaffold);
    expect(settingsPage!.node.type, FFWidgetType.Scaffold);
  });
}
