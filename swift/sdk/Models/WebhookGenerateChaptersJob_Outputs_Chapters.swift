import Foundation

public struct WebhookGenerateChaptersJob_Outputs_Chapters: Codable {
    public let startTime: Double
    public let title: String

    public init(
        startTime: Double,
        title: String
    ) {
        self.startTime = startTime
        self.title = title
    }

    enum CodingKeys: String, CodingKey {
        case startTime = "start_time"
        case title
    }
}
