#include "http_client.h"
#include <sstream>
#include <chrono>
#include <iomanip>
#include <iostream>

namespace ink_node {

HttpClient::HttpClient(const std::string& server_url, const std::string& node_id)
    : server_url_(server_url), node_id_(node_id) {}

HttpClient::~HttpClient() {}

std::string HttpClient::toJson(const std::vector<SensorReading>& readings) {
    std::ostringstream oss;
    oss << "{";
    oss << "\"node_id\":\"" << node_id_ << "\",";
    oss << "\"readings\":[";
    
    for (size_t i = 0; i < readings.size(); ++i) {
        if (i > 0) oss << ",";
        oss << "{";
        oss << "\"sensor_id\":\"" << readings[i].sensor_id << "\",";
        oss << "\"temperature\":" << std::fixed << std::setprecision(2) << readings[i].temperature << ",";
        oss << "\"timestamp\":" << readings[i].timestamp << ",";
        oss << "\"position_x\":" << std::fixed << std::setprecision(1) << readings[i].position_x << ",";
        oss << "\"position_y\":" << std::fixed << std::setprecision(1) << readings[i].position_y;
        oss << "}";
    }
    
    oss << "]}";
    return oss.str();
}

bool HttpClient::sendReadings(const std::vector<SensorReading>& readings) {
    std::string json_data = toJson(readings);
    
    std::cout << "[HTTP POST] " << server_url_ << "/api/readings" << std::endl;
    std::cout << "Data: " << json_data << std::endl;
    
    return true;
}

bool HttpClient::sendHeartbeat() {
    std::cout << "[Heartbeat] Node " << node_id_ << " is alive" << std::endl;
    return true;
}

}  // namespace ink_node
