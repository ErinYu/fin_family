import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import '../../providers/ledger_provider.dart';
import '../../providers/transaction_provider.dart';
import '../../widgets/budget_progress_card.dart';
import '../../widgets/summary_card.dart';
import '../../widgets/transaction_list_tile.dart';

class DashboardScreen extends StatelessWidget {
  const DashboardScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final ledgerProvider = context.watch<LedgerProvider>();
    final transactionProvider = context.watch<TransactionProvider>();

    final selectedLedger = ledgerProvider.selectedLedger;

    if (selectedLedger == null) {
      return Scaffold(
        body: Center(
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(
                Icons.account_balance_wallet_outlined,
                size: 64,
                color: Colors.grey[400],
              ),
              const SizedBox(height: 16),
              Text(
                'No ledger yet',
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 8),
              Text(
                'Create your first ledger to get started',
                style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      color: Colors.grey[600],
                    ),
              ),
              const SizedBox(height: 24),
              ElevatedButton.icon(
                onPressed: () => _showCreateLedgerDialog(context),
                icon: const Icon(Icons.add_rounded),
                label: const Text('Create Ledger'),
              ),
            ],
          ),
        ),
      );
    }

    final transactions = transactionProvider.transactions
        .where((t) => t.ledgerId == selectedLedger.id)
        .toList();

    final incomeTransactions = transactions
        .where((t) => t.type.name == 'income')
        .fold<double>(0, (sum, t) => sum + t.amount);

    final expenseTransactions = transactions
        .where((t) => t.type.name == 'expense')
        .fold<double>(0, (sum, t) => sum + t.amount);

    return Scaffold(
      appBar: AppBar(
        title: Text(selectedLedger.name),
        actions: [
          IconButton(
            icon: const Icon(Icons.add_rounded),
            onPressed: () => _showAddTransactionDialog(context),
          ),
          PopupMenuButton<String>(
            onSelected: (value) {
              if (value == 'create_ledger') {
                _showCreateLedgerDialog(context);
              }
            },
            itemBuilder: (context) => [
              const PopupMenuItem(
                value: 'create_ledger',
                child: Row(
                  children: [
                    Icon(Icons.create_new_folder_rounded),
                    SizedBox(width: 12),
                    Text('Create Ledger'),
                  ],
                ),
              ),
            ],
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: () async {
          await transactionProvider.loadTransactions(selectedLedger.id);
        },
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Row(
              children: [
                Expanded(
                  child: SummaryCard(
                    title: 'Income',
                    amount: incomeTransactions,
                    icon: Icons.arrow_downward_rounded,
                    color: Colors.green,
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: SummaryCard(
                    title: 'Expenses',
                    amount: expenseTransactions,
                    icon: Icons.arrow_upward_rounded,
                    color: Colors.red,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            SummaryCard(
              title: 'Balance',
              amount: incomeTransactions - expenseTransactions,
              icon: Icons.account_balance_wallet_rounded,
              color: incomeTransactions >= expenseTransactions
                  ? Colors.green
                  : Colors.red,
            ),
            const SizedBox(height: 24),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Text(
                  'Recent Transactions',
                  style: Theme.of(context).textTheme.titleLarge,
                ),
                TextButton.icon(
                  onPressed: () {},
                  icon: const Icon(Icons.chevron_right_rounded),
                  label: const Text('See All'),
                ),
              ],
            ),
            const SizedBox(height: 12),
            transactions.isEmpty
                ? Center(
                    child: Padding(
                      padding: const EdgeInsets.all(32),
                      child: Column(
                        children: [
                          Icon(
                            Icons.receipt_long_outlined,
                            size: 48,
                            color: Colors.grey[400],
                          ),
                          const SizedBox(height: 16),
                          Text(
                            'No transactions yet',
                            style: Theme.of(context).textTheme.titleMedium?.copyWith(
                                  color: Colors.grey[600],
                                ),
                          ),
                        ],
                      ),
                    ),
                  )
                : ListView.separated(
                    shrinkWrap: true,
                    physics: const NeverScrollableScrollPhysics(),
                    itemCount: transactions.length > 5 ? 5 : transactions.length,
                    separatorBuilder: (context, index) => const SizedBox(height: 8),
                    itemBuilder: (context, index) {
                      return TransactionListTile(
                        transaction: transactions[index],
                      );
                    },
                  ),
          ],
        ),
      ),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: () => _showAddTransactionDialog(context),
        icon: const Icon(Icons.add_rounded),
        label: const Text('Add Transaction'),
      ),
    );
  }

  void _showCreateLedgerDialog(BuildContext context) {
    final nameController = TextEditingController();
    final formKey = GlobalKey<FormState>();

    showDialog(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Create Ledger'),
        content: Form(
          key: formKey,
          child: TextFormField(
            controller: nameController,
            decoration: const InputDecoration(
              labelText: 'Ledger Name',
              hintText: 'Family Finances',
            ),
            validator: (value) {
              if (value == null || value.isEmpty) {
                return 'Please enter a name';
              }
              return null;
            },
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Cancel'),
          ),
          ElevatedButton(
            onPressed: () async {
              if (formKey.currentState!.validate()) {
                final success = await context.read<LedgerProvider>().createLedger(
                      name: nameController.text,
                      type: LedgerType.shared,
                    );
                if (context.mounted && success != null) {
                  Navigator.pop(context);
                  context.read<LedgerProvider>().selectLedger(success);
                }
              }
            },
            child: const Text('Create'),
          ),
        ],
      ),
    );
  }

  void _showAddTransactionDialog(BuildContext context) {
    // TODO: Implement add transaction dialog
    ScaffoldMessenger.of(context).showSnackBar(
      const SnackBar(content: Text('Add transaction feature coming soon')),
    );
  }
}
