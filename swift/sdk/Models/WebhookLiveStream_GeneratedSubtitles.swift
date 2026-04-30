import Foundation

public struct WebhookLiveStream_GeneratedSubtitles: Codable {
    public let name: String
    public let passthrough: String?
    public let languageCode: WebhookLiveStream_GeneratedSubtitles_LanguageCode
    public let transcriptionVocabularyIds: [String]?

    public init(
        name: String,
        passthrough: String? = nil,
        languageCode: WebhookLiveStream_GeneratedSubtitles_LanguageCode,
        transcriptionVocabularyIds: [String]? = nil
    ) {
        self.name = name
        self.passthrough = passthrough
        self.languageCode = languageCode
        self.transcriptionVocabularyIds = transcriptionVocabularyIds
    }

    enum CodingKeys: String, CodingKey {
        case name
        case passthrough
        case languageCode = "language_code"
        case transcriptionVocabularyIds = "transcription_vocabulary_ids"
    }
}
