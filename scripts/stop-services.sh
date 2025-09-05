#!/bin/bash

echo "🛑 Stopping Skywalking Basic Microservices..."

# Function to stop a service by PID file
stop_service() {
    local service_name=$1
    local pid_file=$2
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        if ps -p $pid > /dev/null 2>&1; then
            echo "🛑 Stopping $service_name (PID: $pid)..."
            kill $pid
            sleep 2
            if ps -p $pid > /dev/null 2>&1; then
                echo "⚠️  Force killing $service_name..."
                kill -9 $pid
            fi
            echo "✅ $service_name stopped"
        else
            echo "⚠️  $service_name is not running"
        fi
        rm -f "$pid_file"
    else
        echo "⚠️  No PID file found for $service_name"
    fi
}

# Stop all services
stop_service "User Service" "/tmp/skywalking_user_pid"
stop_service "Product Service" "/tmp/skywalking_product_pid"
stop_service "Order Service" "/tmp/skywalking_order_pid"

# Alternative method: kill by port
echo "🔍 Checking for any remaining processes on ports..."

for port in 8080 8081 8082; do
    pid=$(lsof -ti:$port)
    if [ ! -z "$pid" ]; then
        echo "🛑 Killing process on port $port (PID: $pid)"
        kill -9 $pid 2>/dev/null || true
    fi
done

echo ""
echo "✅ All services stopped!"
echo "🗄️  PostgreSQL is still running (use 'sudo systemctl stop postgresql' to stop it)"
