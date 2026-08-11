import Foundation

public struct SourceMuxApiGenerateSubtitlesParams: Codable {
    public let languageCode: String?
    public let sourceAudioLanguage: String?

    public init(
        languageCode: String? = nil,
        sourceAudioLanguage: String? = nil
    ) {
        self.languageCode = languageCode
        self.sourceAudioLanguage = sourceAudioLanguage
    }

    enum CodingKeys: String, CodingKey {
        case languageCode = "language_code"
        case sourceAudioLanguage = "source_audio_language"
    }
}
