// // Auto-refresh page every 3 seconds
// let autoRefresh = true;
// let refreshInterval;

// function startAutoRefresh() {
//     if (autoRefresh) {
//         refreshInterval = setTimeout(function() {
//             location.reload();
//         }, 3000);
//     }
// }

// Toggle auto-refresh
function toggleAutoRefresh() {
    // autoRefresh = !autoRefresh;
    
    if (autoRefresh) {
        console.log('Auto-refresh enabled');
        // startAutoRefresh();
    } else {
        console.log('Auto-refresh disabled');
        clearTimeout(refreshInterval);
    }
}

// Simulate flash sale
function simulateFlashSale() {
    if(confirm('This will create 100 test orders. Continue?')) {
        fetch('/api/flash-sale', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            }
        })
        .then(response => {
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }
            return response.json();
        })
        .then(data => {
            alert('✅ Flash sale started! ' + data.orders_created + ' orders created.');
            location.reload();
        })
        .catch(error => {
            console.error('Error:', error);
            alert('❌ Failed to start flash sale:\n' + error.message);
        });
    }
}

// Clear all jobs
function clearJobs() {
    if(confirm('This will clear all jobs. Are you sure?')) {
        fetch('/api/clear-jobs', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            }
        })
        .then(response => {
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }
            return response.json();
        })
        .then(data => {
            alert('✅ All jobs cleared!');
            location.reload();
        })
        .catch(error => {
            console.error('Error:', error);
            alert('❌ Failed to clear jobs:\n' + error.message);
        });
    }
}

// Create test orders
function createOrders(count) {
    if(confirm(`Create ${count} test order(s)?`)) {
        fetch('/api/create-test-orders', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({count: count})
        })
        .then(response => response.json())
        .then(data => {
            alert(`${data.created} orders created successfully!`);
            window.location.href = '/orders';
        })
        .catch(error => {
            console.error('Error:', error);
            alert('Failed to create orders');
        });
    }
}

// Update stats without full page reload (optional enhancement)
function updateStats() {
    fetch('/api/stats')
        .then(response => response.json())
        .then(data => {
            // Update DOM elements with new data
            document.querySelector('.total-jobs').textContent = data.total_jobs;
            document.querySelector('.completed').textContent = data.completed;
            document.querySelector('.processing').textContent = data.processing;
            document.querySelector('.failed').textContent = data.failed;
        })
        .catch(error => {
            console.error('Error fetching stats:', error);
        });
}

// Initialize when page loads
document.addEventListener('DOMContentLoaded', function() {
    console.log('GoQueue Dashboard Loaded');
    
    // Start auto-refresh
    // startAutoRefresh();
    
    // Add keyboard shortcut: Press 'R' to toggle auto-refresh
    document.addEventListener('keypress', function(e) {
        if (e.key === 'r' || e.key === 'R') {
            // toggleAutoRefresh();
        }
    });
});

document.getElementById("orderForm")?.addEventListener("submit", function (e) {
    e.preventDefault(); // stop normal form submit

    const formData = new FormData(this);

    fetch('/api/submit-order', {
        method: 'POST',
        body: formData
    })
    .then(() => {
        window.location.href = "/orders"; // 🔥 manual redirect
    })
    .catch(err => {
        alert("Failed to submit order");
        console.error(err);
    });
});


// Show notification
function showNotification(message, type = 'info') {
    const notification = document.createElement('div');
    notification.className = `notification notification-${type}`;
    notification.textContent = message;
    notification.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        padding: 15px 20px;
        background: ${type === 'success' ? '#48bb78' : type === 'error' ? '#f56565' : '#667eea'};
        color: white;
        border-radius: 6px;
        box-shadow: 0 4px 12px rgba(0,0,0,0.15);
        z-index: 1000;
        animation: slideIn 0.3s ease-out;
    `;
    
    document.body.appendChild(notification);
    
    setTimeout(() => {
        notification.style.animation = 'slideOut 0.3s ease-out';
        setTimeout(() => notification.remove(), 300);
    }, 3000);
}

// Add CSS for notification animations
const style = document.createElement('style');
style.textContent = `
    @keyframes slideIn {
        from {
            transform: translateX(400px);
            opacity: 0;
        }
        to {
            transform: translateX(0);
            opacity: 1;
        }
    }
    
    @keyframes slideOut {
        from {
            transform: translateX(0);
            opacity: 1;
        }
        to {
            transform: translateX(400px);
            opacity: 0;
        }
    }
`;
document.head.appendChild(style);
