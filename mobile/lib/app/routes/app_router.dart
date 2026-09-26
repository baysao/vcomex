import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../../features/auth/presentation/screens/login_screen.dart';
import '../../features/auth/providers/auth_provider.dart';
import '../../features/home/presentation/screens/home_screen.dart';
import '../../features/portfolio/presentation/screens/portfolio_screen.dart';
import '../../features/settings/presentation/screens/menu_settings_screen.dart';
import '../../features/trading/presentation/screens/trading_screen.dart';
import '../../features/watchlist/presentation/screens/watchlist_screen.dart';

/// Đường dẫn 5 tab chính (thứ tự khớp BottomNavigationBar).
const List<String> _tabPaths = ['/home', '/market', '/trade', '/assets', '/menu'];

/// GoRouter + Auth Guard:
/// - Chưa đăng nhập → redirect về `/login` (trừ chính `/login`).
/// - Đã đăng nhập truy cập `/login` → redirect về `/home`.
/// - `refreshListenable` kích hoạt lại redirect mỗi khi auth state thay đổi.
final routerProvider = Provider<GoRouter>((ref) {
  final refreshListenable = _AuthRefreshListenable(ref);
  ref.onDispose(refreshListenable.dispose);

  final router = GoRouter(
    initialLocation: '/home',
    refreshListenable: refreshListenable,
    redirect: (context, state) {
      final auth = ref.read(authProvider);
      final loggingIn = state.matchedLocation == '/login';
      if (!auth.isAuthenticated && !loggingIn) return '/login';
      if (auth.isAuthenticated && loggingIn) return '/home';
      return null;
    },
    routes: [
      GoRoute(
        path: '/login',
        builder: (context, state) => const LoginScreen(),
      ),
      ShellRoute(
        builder: (context, state, child) => AppShell(child: child),
        routes: [
          GoRoute(
            path: '/home',
            builder: (_, __) => const HomeScreen(),
          ),
          GoRoute(
            path: '/market',
            builder: (_, __) => const WatchlistScreen(),
          ),
          GoRoute(
            path: '/trade',
            builder: (_, __) => const TradingScreen(),
          ),
          GoRoute(
            path: '/assets',
            builder: (_, __) => const PortfolioScreen(),
          ),
          GoRoute(
            path: '/menu',
            builder: (_, __) => const MenuSettingsScreen(),
          ),
        ],
      ),
    ],
  );
  ref.onDispose(router.dispose);
  return router;
});

/// Lắng nghe thay đổi auth state → báo router đánh giá lại redirect.
class _AuthRefreshListenable extends ChangeNotifier {
  _AuthRefreshListenable(Ref ref) {
    ref.listen<AuthState>(authProvider, (_, __) => notifyListeners());
  }
}

/// Shell chứa BottomNavigationBar 5 tab (Trang chủ | Bảng giá | Giao dịch | Tài sản | Menu).
class AppShell extends StatelessWidget {
  const AppShell({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final location = GoRouterState.of(context).uri.path;
    final selectedIndex = _tabPaths.indexWhere(location.startsWith);
    return Scaffold(
      body: child,
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: selectedIndex < 0 ? 0 : selectedIndex,
        onTap: (index) => context.go(_tabPaths[index]),
        items: const [
          BottomNavigationBarItem(icon: Icon(Icons.home_outlined), label: 'Trang chủ'),
          BottomNavigationBarItem(icon: Icon(Icons.show_chart), label: 'Bảng giá'),
          BottomNavigationBarItem(icon: Icon(Icons.swap_vert), label: 'Giao dịch'),
          BottomNavigationBarItem(
            icon: Icon(Icons.account_balance_wallet_outlined),
            label: 'Tài sản',
          ),
          BottomNavigationBarItem(icon: Icon(Icons.menu), label: 'Menu'),
        ],
      ),
    );
  }
}