import Foundation

public struct Hotspot: Codable {
    public let startMs: Int64
    public let endMs: Int64
    public let score: Double

    public init(
        startMs: Int64,
        endMs: Int64,
        score: Double
    ) {
        self.startMs = startMs
        self.endMs = endMs
        self.score = score
    }

    enum CodingKeys: String, CodingKey {
        case startMs = "start_ms"
        case endMs = "end_ms"
        case score
    }
}
