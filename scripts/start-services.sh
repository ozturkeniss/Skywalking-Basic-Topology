#!/bin/bash

echo "🚀 Starting Skywalking Basic Microservices..."

# Function to check if a port is available
check_port() {
    local port=$1
    if lsof -Pi :$port -sTCP:LISTEN -t >/dev/null ; then
        echo "⚠️  Port $port is already in use"
        return 1
    else
        echo "✅ Port $port is available"
        return 0
    fi
}

# Check required ports
echo "🔍 Checking ports..."
check_port 8080 || exit 1
check_port 8081 || exit 1
check_port 8082 || exit 1
check_port 5432 || echo "⚠️  PostgreSQL might already be running on port 5432"

# Start PostgreSQL if not running
echo "🗄️  Starting PostgreSQL..."
sudo systemctl start postgresql

# Wait a bit for PostgreSQL to start
sleep 2

# Start User Service
echo "👤 Starting User Service on port 8080..."
cd /home/tair/Masaüstü/skywalking-basic
go run cmd/userservice/main.go &
USER_PID=$!
echo "User Service PID: $USER_PID"

# Wait a bit and start Product Service
sleep 3
echo "📦 Starting Product Service on port 8081..."
go run cmd/productservice/main.go &
PRODUCT_PID=$!
echo "Product Service PID: $PRODUCT_PID"

# Wait a bit and start Order Service
sleep 3
echo "📋 Starting Order Service on port 8082..."
go run cmd/orderservice/main.go &
ORDER_PID=$!
echo "Order Service PID: $ORDER_PID"

# Save PIDs to file for easy cleanup
echo "$USER_PID" > /tmp/skywalking_user_pid
echo "$PRODUCT_PID" > /tmp/skywalking_product_pid
echo "$ORDER_PID" > /tmp/skywalking_order_pid

echo ""
echo "🎉 All services started successfully!"
echo "👤 User Service:    http://localhost:8080"
echo "📦 Product Service: http://localhost:8081"
echo "📋 Order Service:   http://localhost:8082"
echo ""
echo "🔍 Health Checks:"
echo "curl http://localhost:8080/health"
echo "curl http://localhost:8081/health"
echo "curl http://localhost:8082/health"
echo ""
echo "🛑 To stop services: ./scripts/stop-services.sh"
echo ""
echo "📊 Service PIDs saved to /tmp/skywalking_*_pid files"
