#include <iostream>
#include <thread>
#include <chrono>
#include <csignal>
#include "temperature_sensor.h"
#include "http_client.h"

using namespace ink_node;

volatile sig_atomic_t stop = 0;

void signal_handler(int signal) {
    stop = 1;
}

int main(int argc, char* argv[]) {
    std::string node_id = "node-001";
    std::string server_url = "http://localhost:8080";
    int interval_ms = 2000;

    if (argc > 1) node_id = argv[1];
    if (argc > 2) server_url = argv[2];
    if (argc > 3) interval_ms = std::stoi(argv[3]);

    std::signal(SIGINT, signal_handler);
    std::signal(SIGTERM, signal_handler);

    std::cout << "=== 徽墨烧烟温度监控节点 (Ink-Node) ===" << std::endl;
    std::cout << "节点ID: " << node_id << std::endl;
    std::cout << "服务器地址: " << server_url << std::endl;
    std::cout << "采集间隔: " << interval_ms << "ms" << std::endl;

    SensorManager sensor_manager;
    
    sensor_manager.addSensor("sensor-top-left", 50, 50);
    sensor_manager.addSensor("sensor-top-center", 150, 50);
    sensor_manager.addSensor("sensor-top-right", 250, 50);
    sensor_manager.addSensor("sensor-middle-left", 50, 150);
    sensor_manager.addSensor("sensor-center", 150, 150);
    sensor_manager.addSensor("sensor-middle-right", 250, 150);
    sensor_manager.addSensor("sensor-bottom-left", 50, 250);
    sensor_manager.addSensor("sensor-bottom-center", 150, 250);
    sensor_manager.addSensor("sensor-bottom-right", 250, 250);

    std::cout << "已初始化 " << sensor_manager.getSensorCount() << " 个温度传感器" << std::endl;

    HttpClient http_client(server_url, node_id);

    std::cout << "开始采集温度数据... (按 Ctrl+C 停止)" << std::endl;

    while (!stop) {
        auto readings = sensor_manager.readAllSensors();
        
        std::cout << "\n--- 温度读数 (" << readings.size() << " 个传感器) ---" << std::endl;
        for (const auto& r : readings) {
            std::cout << r.sensor_id << ": " 
                      << r.temperature << "°C "
                      << "位置(" << r.position_x << "," << r.position_y << ")" 
                      << std::endl;
        }

        http_client.sendReadings(readings);
        http_client.sendHeartbeat();

        std::this_thread::sleep_for(std::chrono::milliseconds(interval_ms));
    }

    std::cout << "\n节点已停止，再见！" << std::endl;
    return 0;
}
