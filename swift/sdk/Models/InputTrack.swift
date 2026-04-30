import Foundation

public struct InputTrack: Codable {
    public let type: String
    public let duration: Double?
    public let encoding: String?
    public let width: Int64?
    public let height: Int64?
    public let frameRate: Double?
    public let sampleRate: Int64?
    public let sampleSize: Int64?
    public let channels: Int64?

    public init(
        type: String,
        duration: Double? = nil,
        encoding: String? = nil,
        width: Int64? = nil,
        height: Int64? = nil,
        frameRate: Double? = nil,
        sampleRate: Int64? = nil,
        sampleSize: Int64? = nil,
        channels: Int64? = nil
    ) {
        self.type = type
        self.duration = duration
        self.encoding = encoding
        self.width = width
        self.height = height
        self.frameRate = frameRate
        self.sampleRate = sampleRate
        self.sampleSize = sampleSize
        self.channels = channels
    }

    enum CodingKeys: String, CodingKey {
        case type
        case duration
        case encoding
        case width
        case height
        case frameRate = "frame_rate"
        case sampleRate = "sample_rate"
        case sampleSize = "sample_size"
        case channels
    }
}
