// Global variables
let accounts = [];
let categories = [];
let categoryChart = null;
let trendChart = null;

// Initialize dashboard
document.addEventListener('DOMContentLoaded', function() {
    loadDashboard();
    loadAccounts();
    loadCategories();
    setDefaultDate();
});

// Load dashboard data
async function loadDashboard() {
    try {
        const response = await fetch('/api/dashboard');
        const data = await response.json();

        // Update stats
        document.getElementById('totalBalance').textContent = formatCurrency(data.total_balance);
        document.getElementById('monthlyIncome').textContent = formatCurrency(data.monthly_income);
        document.getElementById('monthlyExpenses').textContent = formatCurrency(data.monthly_expenses);

        const netSavings = data.net_savings;
        const netSavingsEl = document.getElementById('netSavings');
        netSavingsEl.textContent = formatCurrency(netSavings);
        netSavingsEl.className = 'stat-value ' + (netSavings >= 0 ? 'positive' : 'negative');

        // Display accounts
        displayAccounts(data.account_balances);

        // Display recent transactions
        displayRecentTransactions(data.recent_transactions);

        // Update charts
        updateCategoryChart(data.category_spending);
        loadTrendChart();

        // Load AI insights
        loadAIInsights();

    } catch (error) {
        console.error('Error loading dashboard:', error);
        alert('Failed to load dashboard data');
    }
}

// Load accounts
async function loadAccounts() {
    try {
        const response = await fetch('/api/accounts');
        accounts = await response.json();
        updateAccountSelect();
    } catch (error) {
        console.error('Error loading accounts:', error);
    }
}

// Load categories
async function loadCategories() {
    try {
        const response = await fetch('/api/categories');
        categories = await response.json();
        updateCategoryOptions();
    } catch (error) {
        console.error('Error loading categories:', error);
    }
}

// Display accounts
function displayAccounts(accountBalances) {
    const container = document.getElementById('accountsList');

    if (!accountBalances || accountBalances.length === 0) {
        container.innerHTML = '<p style="padding: 20px; color: var(--text-secondary);">Счета не найдены. Добавьте первый счёт!</p>';
        return;
    }

    container.innerHTML = accountBalances.map(acc => `
        <div class="transaction-item">
            <div class="transaction-icon" style="background-color: #3B82F6;">💳</div>
            <div class="transaction-details">
                <div class="transaction-description">${acc.account_name}</div>
                <div class="transaction-meta">${capitalizeFirst(acc.type)}</div>
            </div>
            <div class="transaction-amount">${formatCurrency(acc.balance)}</div>
        </div>
    `).join('');
}

// Display recent transactions
function displayRecentTransactions(transactions) {
    const container = document.getElementById('recentTransactions');

    if (!transactions || transactions.length === 0) {
        container.innerHTML = '<p style="padding: 20px; color: var(--text-secondary);">Транзакции отсутствуют. Добавьте первую транзакцию!</p>';
        return;
    }

    container.innerHTML = transactions.map(tx => `
        <div class="transaction-item">
            <div class="transaction-icon" style="background-color: ${tx.category_color};">${tx.category_icon}</div>
            <div class="transaction-details">
                <div class="transaction-description">${tx.description}</div>
                <div class="transaction-meta">${tx.category_name} • ${formatDate(tx.date)}</div>
            </div>
            <div class="transaction-amount ${tx.type}">${tx.type === 'income' ? '+' : '-'}${formatCurrency(tx.amount)}</div>
        </div>
    `).join('');
}

// Update category chart
function updateCategoryChart(categorySpending) {
    const ctx = document.getElementById('categoryChart');

    if (!categorySpending || categorySpending.length === 0) {
        ctx.parentElement.innerHTML = '<p style="padding: 40px; text-align: center; color: var(--text-secondary);">Нет данных о расходах</p>';
        return;
    }

    const data = {
        labels: categorySpending.map(c => c.category_name),
        datasets: [{
            data: categorySpending.map(c => c.total),
            backgroundColor: categorySpending.map(c => c.category_color),
            borderWidth: 0
        }]
    };

    if (categoryChart) {
        categoryChart.destroy();
    }

    categoryChart = new Chart(ctx, {
        type: 'doughnut',
        data: data,
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    position: 'bottom',
                    labels: {
                        padding: 15,
                        font: {
                            family: 'Inter',
                            size: 12
                        }
                    }
                },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            const label = context.label || '';
                            const value = formatCurrency(context.raw);
                            const percent = categorySpending[context.dataIndex].percentage.toFixed(1);
                            return `${label}: ${value} (${percent}%)`;
                        }
                    }
                }
            }
        }
    });
}

// Global variable for current timeframe
let currentTimeframe = 6;

// Load and update trend chart
async function loadTrendChart(months = currentTimeframe) {
    currentTimeframe = months;
    try {
        const response = await fetch(`/api/dashboard/trend?months=${months}`);
        const trendData = await response.json();

        const ctx = document.getElementById('trendChart');

        const data = {
            labels: trendData.map(d => d.month),
            datasets: [
                {
                    label: 'Доходы',
                    data: trendData.map(d => d.income),
                    borderColor: '#22C55E',
                    backgroundColor: 'rgba(34, 197, 94, 0.1)',
                    tension: 0.4
                },
                {
                    label: 'Расходы',
                    data: trendData.map(d => d.expense),
                    borderColor: '#EF4444',
                    backgroundColor: 'rgba(239, 68, 68, 0.1)',
                    tension: 0.4
                }
            ]
        };

        if (trendChart) {
            trendChart.destroy();
        }

        trendChart = new Chart(ctx, {
            type: 'line',
            data: data,
            options: {
                responsive: true,
                maintainAspectRatio: false,
                plugins: {
                    legend: {
                        position: 'bottom'
                    }
                },
                scales: {
                    y: {
                        beginAtZero: true,
                        ticks: {
                            callback: function(value) {
                                return '₽' + value.toLocaleString('ru-RU');
                            }
                        }
                    }
                }
            }
        });

        // Update active button state
        document.querySelectorAll('.timeframe-btn').forEach(btn => {
            btn.classList.remove('active');
        });
        document.querySelector(`.timeframe-btn[data-months="${months}"]`)?.classList.add('active');
    } catch (error) {
        console.error('Error loading trend chart:', error);
    }
}

// Load AI insights
async function loadAIInsights() {
    try {
        const response = await fetch('/api/ai/insights');
        const insights = await response.json();

        const container = document.getElementById('aiInsights');

        if (!insights || insights.length === 0) {
            container.innerHTML = '<p style="padding: 20px; color: var(--text-secondary);">Рекомендации отсутствуют. Создайте первый AI анализ!</p>';
            return;
        }

        container.innerHTML = insights.slice(0, 3).map(insight => `
            <div style="padding: 16px; border-left: 4px solid ${getSeverityColor(insight.severity)}; background-color: var(--bg-secondary); border-radius: 8px; margin-bottom: 12px;">
                <div style="font-weight: 600; margin-bottom: 8px;">${insight.title}</div>
                <div style="color: var(--text-secondary); font-size: 14px;">${insight.message}</div>
                <div style="margin-top: 8px; font-size: 12px; color: var(--text-secondary);">${formatDate(insight.created_at)}</div>
            </div>
        `).join('');
    } catch (error) {
        console.error('Error loading AI insights:', error);
    }
}

// Generate new AI insight
async function generateInsight() {
    const button = event.target;
    button.disabled = true;
    button.innerHTML = '<span class="loading"></span> Generating...';

    try {
        const response = await fetch('/api/ai/analyze', {
            method: 'POST'
        });

        if (!response.ok) {
            throw new Error('Failed to generate insight');
        }

        await loadAIInsights();
        button.innerHTML = 'Generate New Insight';
        button.disabled = false;
    } catch (error) {
        console.error('Error generating insight:', error);
        alert('Не удалось создать анализ. Проверьте правильность ANTHROPIC_API_KEY в настройках.');
        button.innerHTML = 'Создать анализ';
        button.disabled = false;
    }
}

// Modal functions
function openAddTransactionModal() {
    document.getElementById('transactionModal').classList.add('active');
}

function openAddAccountModal() {
    document.getElementById('accountModal').classList.add('active');
}

function closeModal(modalId) {
    document.getElementById(modalId).classList.remove('active');
}

// Add transaction
async function addTransaction(event) {
    event.preventDefault();

    const transaction = {
        type: document.getElementById('txType').value,
        amount: parseFloat(document.getElementById('txAmount').value),
        description: document.getElementById('txDescription').value,
        category_id: parseInt(document.getElementById('txCategory').value),
        account_id: parseInt(document.getElementById('txAccount').value),
        date: new Date(document.getElementById('txDate').value + 'T12:00:00').toISOString(),
        tags: []
    };

    try {
        const response = await fetch('/api/transactions', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(transaction)
        });

        if (!response.ok) {
            throw new Error('Failed to add transaction');
        }

        closeModal('transactionModal');
        document.getElementById('transactionForm').reset();
        setDefaultDate();
        loadDashboard();
        alert('Транзакция успешно добавлена!');
    } catch (error) {
        console.error('Error adding transaction:', error);
        alert('Не удалось добавить транзакцию');
    }
}

// Add account
async function addAccount(event) {
    event.preventDefault();

    const account = {
        name: document.getElementById('accName').value,
        type: document.getElementById('accType').value,
        balance: parseFloat(document.getElementById('accBalance').value),
        currency: 'USD',
        color: '#3B82F6',
        icon: '💳',
        is_active: true
    };

    try {
        const response = await fetch('/api/accounts', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(account)
        });

        if (!response.ok) {
            throw new Error('Failed to add account');
        }

        closeModal('accountModal');
        document.getElementById('accountForm').reset();
        loadAccounts();
        loadDashboard();
        alert('Счёт успешно добавлен!');
    } catch (error) {
        console.error('Error adding account:', error);
        alert('Не удалось добавить счёт');
    }
}

// Update category options based on transaction type
function updateCategoryOptions() {
    const type = document.getElementById('txType').value;
    const categorySelect = document.getElementById('txCategory');

    const filteredCategories = categories.filter(c => c.type === type);

    categorySelect.innerHTML = filteredCategories.map(cat =>
        `<option value="${cat.id}">${cat.icon} ${cat.name}</option>`
    ).join('');
}

// Update account select options
function updateAccountSelect() {
    const accountSelect = document.getElementById('txAccount');

    accountSelect.innerHTML = accounts.map(acc =>
        `<option value="${acc.id}">${acc.name} ($${acc.balance.toFixed(2)})</option>`
    ).join('');
}

// Set default date to today
function setDefaultDate() {
    const today = new Date().toISOString().split('T')[0];
    document.getElementById('txDate').value = today;
}

// Utility functions
function formatCurrency(amount) {
    return '₽' + Math.abs(amount).toFixed(2).replace(/\B(?=(\d{3})+(?!\d))/g, ' ');
}

function formatDate(dateString) {
    const date = new Date(dateString);
    const today = new Date();
    const yesterday = new Date(today);
    yesterday.setDate(yesterday.getDate() - 1);

    if (date.toDateString() === today.toDateString()) {
        return 'Сегодня';
    } else if (date.toDateString() === yesterday.toDateString()) {
        return 'Вчера';
    } else {
        return date.toLocaleDateString('ru-RU', { month: 'short', day: 'numeric', year: 'numeric' });
    }
}

function capitalizeFirst(str) {
    return str.charAt(0).toUpperCase() + str.slice(1).replace('_', ' ');
}

function getSeverityColor(severity) {
    const colors = {
        'info': '#3B82F6',
        'warning': '#F59E0B',
        'critical': '#EF4444'
    };
    return colors[severity] || colors.info;
}

// Close modal when clicking outside
window.onclick = function(event) {
    if (event.target.classList.contains('modal')) {
        event.target.classList.remove('active');
    }
}
