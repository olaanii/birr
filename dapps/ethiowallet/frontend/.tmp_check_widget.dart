import 'package:flutterflow_ai/flutterflow_ai.dart';

void main() {
  final widget = Container(
    name: 'DashboardTopBar',
    padding: EdgeInsets.symmetric(horizontal: 20, vertical: 16),
    child: Row(
      mainAxis: MainAxis.spaceBetween,
      crossAxis: CrossAxis.center,
      spacing: 12,
      children: [
        Container(
          width: 40,
          height: 40,
          borderRadius: 20,
          color: Colors.secondaryBackground,
          borderColor: Colors.alternate,
          borderWidth: 1,
          child: Image(
            'https://www.figma.com/api/mcp/asset/977c98b6-a459-4ee3-b110-93fe32da74db',
            width: 40,
            height: 40,
            borderRadius: 20,
            fit: ImageFit.cover,
          ),
        ),
        Container(
          width: 240,
          alignment: Alignment.center,
          child: Text(
            'EthioWallet',
            style: Styles.titleLarge,
            color: Colors.primary,
            textAlign: TextAlign.center,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
          ),
        ),
        Icon('notifications', size: 24, color: Colors.primary),
      ],
    ),
  );
  print(widget.name);
}
