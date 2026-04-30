import Foundation

public struct UpdateLiveStreamGeneratedSubtitlesRequest: Codable {
    public let generatedSubtitles: [LiveStreamGeneratedSubtitleRequest]?

    public init(
        generatedSubtitles: [LiveStreamGeneratedSubtitleRequest]? = nil
    ) {
        self.generatedSubtitles = generatedSubtitles
    }

    enum CodingKeys: String, CodingKey {
        case generatedSubtitles = "generated_subtitles"
    }
}
