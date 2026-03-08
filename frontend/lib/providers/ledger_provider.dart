import 'package:flutter/foundation.dart';
import '../services/api_service.dart';
import '../models/ledger.dart';

class LedgerProvider with ChangeNotifier {
  final ApiService apiService;

  List<Ledger> _ledgers = [];
  bool _isLoading = false;
  String? _errorMessage;
  Ledger? _selectedLedger;

  LedgerProvider({required this.apiService});

  List<Ledger> get ledgers => _ledgers;
  bool get isLoading => _isLoading;
  String? get errorMessage => _errorMessage;
  Ledger? get selectedLedger => _selectedLedger;

  Future<void> loadLedgers() async {
    _isLoading = true;
    _errorMessage = null;
    notifyListeners();

    try {
      final response = await apiService.get('/api/v1/ledgers');
      final List<dynamic> data = response.data['data'] ?? response.data;
      _ledgers = data.map((json) => Ledger.fromJson(json)).toList();
    } catch (e) {
      _errorMessage = e.toString();
    } finally {
      _isLoading = false;
      notifyListeners();
    }
  }

  Future<Ledger?> createLedger({
    required String name,
    required LedgerType type,
  }) async {
    try {
      final response = await apiService.post('/api/v1/ledgers', data: {
        'name': name,
        'type': type.name,
      });
      final ledger = Ledger.fromJson(response.data['data'] ?? response.data);
      _ledgers.insert(0, ledger);
      notifyListeners();
      return ledger;
    } catch (e) {
      _errorMessage = e.toString();
      notifyListeners();
      return null;
    }
  }

  void selectLedger(Ledger ledger) {
    _selectedLedger = ledger;
    notifyListeners();
  }

  void clearError() {
    _errorMessage = null;
    notifyListeners();
  }
}
