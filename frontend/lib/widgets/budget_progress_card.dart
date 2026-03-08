import 'package:flutter/material.dart';
import '../models/budget.dart';

class BudgetProgressCard extends StatelessWidget {
  final Budget budget;

  const BudgetProgressCard({
    super.key,
    required this.budget,
  });

  @override
  Widget build(BuildContext context) {
    final progress = budget.progressPercent / 100;
    final isOverBudget = budget.isOverBudget;
    final isWarning = !isOverBudget && progress >= (budget.alertThreshold / 100);

    Color progressColor;
    if (isOverBudget) {
      progressColor = Colors.red;
    } else if (isWarning) {
      progressColor = Colors.orange;
    } else {
      progressColor = Theme.of(context).colorScheme.primary;
    }

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Expanded(
                  child: Text(
                    budget.name,
                    style: const TextStyle(fontWeight: FontWeight.w500),
                  ),
                ),
                if (isOverBudget)
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                    decoration: BoxDecoration(
                      color: Colors.red[50],
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: Text(
                      'Over Budget',
                      style: TextStyle(
                        color: Colors.red[700],
                        fontSize: 12,
                        fontWeight: FontWeight.w500,
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 12),
            LinearProgressIndicator(
              value: progress.clamp(0.0, 1.0),
              backgroundColor: Colors.grey[200],
              valueColor: AlwaysStoppedAnimation<Color>(progressColor),
            ),
            const SizedBox(height: 8),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Text(
                  '\$${budget.spent.toStringAsFixed(0)} spent',
                  style: Theme.of(context).textTheme.bodySmall,
                ),
                Text(
                  '\$${budget.amount.toStringAsFixed(0)} budget',
                  style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: Colors.grey[600],
                      ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
