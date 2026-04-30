import Foundation

public struct GenerateTrackSubtitlesRequest: Codable {
    public let generatedSubtitles: [AssetGeneratedSubtitleSettings]

    public init(
        generatedSubtitles: [AssetGeneratedSubtitleSettings]
    ) {
        self.generatedSubtitles = generatedSubtitles
    }

    enum CodingKeys: String, CodingKey {
        case generatedSubtitles = "generated_subtitles"
    }
}
