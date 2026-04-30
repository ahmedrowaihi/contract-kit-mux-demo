import Foundation

public struct LiveStreamGeneratedSubtitleSettings: Codable {
    public let name: String
    public let passthrough: String?
    public let languageCode: LiveStreamGeneratedSubtitleSettings_LanguageCode
    public let transcriptionVocabularyIds: [String]?

    public init(
        name: String,
        passthrough: String? = nil,
        languageCode: LiveStreamGeneratedSubtitleSettings_LanguageCode,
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
