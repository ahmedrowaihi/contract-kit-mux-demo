import Foundation

public struct KeyMomentQuotableSegment: Codable {
    public let startMs: Double
    public let text: String

    public init(
        startMs: Double,
        text: String
    ) {
        self.startMs = startMs
        self.text = text
    }

    enum CodingKeys: String, CodingKey {
        case startMs = "start_ms"
        case text
    }
}
