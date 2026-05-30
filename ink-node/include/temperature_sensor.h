#ifndef TEMPERATURE_SENSOR_H
#define TEMPERATURE_SENSOR_H

#include <string>
#include <vector>
#include <cstdint>

namespace ink_node {

struct SensorReading {
    std::string sensor_id;
    double temperature;
    uint64_t timestamp;
    double position_x;
    double position_y;
};

class TemperatureSensor {
public:
    TemperatureSensor(const std::string& id, double x, double y);
    ~TemperatureSensor();

    bool initialize();
    SensorReading read();
    bool simulateReading(double min_temp, double max_temp);

private:
    std::string sensor_id_;
    double position_x_;
    double position_y_;
    bool is_initialized_;
    double last_temperature_;
};

class SensorManager {
public:
    SensorManager();
    ~SensorManager();

    bool addSensor(const std::string& id, double x, double y);
    std::vector<SensorReading> readAllSensors();
    size_t getSensorCount() const;

private:
    std::vector<TemperatureSensor> sensors_;
};

}  // namespace ink_node

#endif  // TEMPERATURE_SENSOR_H
