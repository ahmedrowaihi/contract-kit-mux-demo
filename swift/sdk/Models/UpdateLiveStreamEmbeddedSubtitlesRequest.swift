import Foundation

public struct UpdateLiveStreamEmbeddedSubtitlesRequest: Codable {
    public let embeddedSubtitles: [LiveStreamEmbeddedSubtitleRequest]?

    public init(
        embeddedSubtitles: [LiveStreamEmbeddedSubtitleRequest]? = nil
    ) {
        self.embeddedSubtitles = embeddedSubtitles
    }

    enum CodingKeys: String, CodingKey {
        case embeddedSubtitles = "embedded_subtitles"
    }
}
