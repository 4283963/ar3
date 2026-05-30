#ifndef HTTP_CLIENT_H
#define HTTP_CLIENT_H

#include <string>
#include <vector>
#include "temperature_sensor.h"

namespace ink_node {

class HttpClient {
public:
    HttpClient(const std::string& server_url, const std::string& node_id);
    ~HttpClient();

    bool sendReadings(const std::vector<SensorReading>& readings);
    bool sendHeartbeat();

private:
    std::string server_url_;
    std::string node_id_;
    std::string toJson(const std::vector<SensorReading>& readings);
};

}  // namespace ink_node

#endif  // HTTP_CLIENT_H
