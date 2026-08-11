import Foundation

public struct OutputSteeringScope: Codable {
    public let startTime: Double?
    public let endTime: Double?

    public init(
        startTime: Double? = nil,
        endTime: Double? = nil
    ) {
        self.startTime = startTime
        self.endTime = endTime
    }

    enum CodingKeys: String, CodingKey {
        case startTime = "start_time"
        case endTime = "end_time"
    }
}
