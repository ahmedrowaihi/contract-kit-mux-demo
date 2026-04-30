import Foundation

public struct Metric: Codable {
    public let value: Double
    public let type: String
    public let name: String
    public let metric: String
    public let measurement: String?

    public init(
        value: Double,
        type: String,
        name: String,
        metric: String,
        measurement: String? = nil
    ) {
        self.value = value
        self.type = type
        self.name = name
        self.metric = metric
        self.measurement = measurement
    }
}
