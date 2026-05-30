#include "temperature_sensor.h"
#include <chrono>
#include <random>
#include <stdexcept>

namespace ink_node {

TemperatureSensor::TemperatureSensor(const std::string& id, double x, double y)
    : sensor_id_(id), position_x_(x), position_y_(y),
      is_initialized_(false), last_temperature_(25.0) {}

TemperatureSensor::~TemperatureSensor() {}

bool TemperatureSensor::initialize() {
    is_initialized_ = true;
    return true;
}

SensorReading TemperatureSensor::read() {
    if (!is_initialized_) {
        throw std::runtime_error("Sensor not initialized");
    }

    SensorReading reading;
    reading.sensor_id = sensor_id_;
    reading.temperature = last_temperature_;
    reading.timestamp = std::chrono::duration_cast<std::chrono::milliseconds>(
        std::chrono::system_clock::now().time_since_epoch()
    ).count();
    reading.position_x = position_x_;
    reading.position_y = position_y_;

    return reading;
}

bool TemperatureSensor::simulateReading(double min_temp, double max_temp) {
    static std::random_device rd;
    static std::mt19937 gen(rd());
    std::uniform_real_distribution<> dis(min_temp, max_temp);

    last_temperature_ = dis(gen);
    return true;
}

SensorManager::SensorManager() {}

SensorManager::~SensorManager() {}

bool SensorManager::addSensor(const std::string& id, double x, double y) {
    TemperatureSensor sensor(id, x, y);
    if (!sensor.initialize()) {
        return false;
    }
    sensors_.push_back(sensor);
    return true;
}

std::vector<SensorReading> SensorManager::readAllSensors() {
    std::vector<SensorReading> readings;
    readings.reserve(sensors_.size());

    for (auto& sensor : sensors_) {
        sensor.simulateReading(150.0, 450.0);
        readings.push_back(sensor.read());
    }

    return readings;
}

size_t SensorManager::getSensorCount() const {
    return sensors_.size();
}

}  // namespace ink_node
