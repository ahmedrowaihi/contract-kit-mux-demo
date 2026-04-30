import Foundation

public struct AbridgedVideoView: Codable {
    public let id: String
    public let viewerOsFamily: String
    public let viewerApplicationName: String
    public let videoTitle: String
    public let totalRowCount: Int64
    public let playerErrorMessage: String
    public let playerErrorCode: String
    public let errorTypeId: Int32
    public let countryCode: String
    public let viewStart: String
    public let viewEnd: String
    public let viewerExperienceScore: Float
    public let watchTime: Int32
    public let playbackFailure: Bool

    public init(
        id: String,
        viewerOsFamily: String,
        viewerApplicationName: String,
        videoTitle: String,
        totalRowCount: Int64,
        playerErrorMessage: String,
        playerErrorCode: String,
        errorTypeId: Int32,
        countryCode: String,
        viewStart: String,
        viewEnd: String,
        viewerExperienceScore: Float,
        watchTime: Int32,
        playbackFailure: Bool
    ) {
        self.id = id
        self.viewerOsFamily = viewerOsFamily
        self.viewerApplicationName = viewerApplicationName
        self.videoTitle = videoTitle
        self.totalRowCount = totalRowCount
        self.playerErrorMessage = playerErrorMessage
        self.playerErrorCode = playerErrorCode
        self.errorTypeId = errorTypeId
        self.countryCode = countryCode
        self.viewStart = viewStart
        self.viewEnd = viewEnd
        self.viewerExperienceScore = viewerExperienceScore
        self.watchTime = watchTime
        self.playbackFailure = playbackFailure
    }

    enum CodingKeys: String, CodingKey {
        case id
        case viewerOsFamily = "viewer_os_family"
        case viewerApplicationName = "viewer_application_name"
        case videoTitle = "video_title"
        case totalRowCount = "total_row_count"
        case playerErrorMessage = "player_error_message"
        case playerErrorCode = "player_error_code"
        case errorTypeId = "error_type_id"
        case countryCode = "country_code"
        case viewStart = "view_start"
        case viewEnd = "view_end"
        case viewerExperienceScore = "viewer_experience_score"
        case watchTime = "watch_time"
        case playbackFailure = "playback_failure"
    }
}
