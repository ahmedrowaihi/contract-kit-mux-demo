import Foundation

public struct VideoViewEvent: Codable {
    public let viewerTime: Int64
    public let playbackTime: Int64
    public let name: String
    public let eventTime: Int64
    public let details: [String: Any]

    public init(
        viewerTime: Int64,
        playbackTime: Int64,
        name: String,
        eventTime: Int64,
        details: [String: Any]
    ) {
        self.viewerTime = viewerTime
        self.playbackTime = playbackTime
        self.name = name
        self.eventTime = eventTime
        self.details = details
    }

    enum CodingKeys: String, CodingKey {
        case viewerTime = "viewer_time"
        case playbackTime = "playback_time"
        case name
        case eventTime = "event_time"
        case details
    }
}
