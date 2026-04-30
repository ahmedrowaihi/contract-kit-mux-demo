import Foundation

public struct UpdateTranscriptionVocabularyRequest: Codable {
    public let name: String?
    public let phrases: [TranscriptionVocabularyPhrase]
    public let passthrough: String?

    public init(
        name: String? = nil,
        phrases: [TranscriptionVocabularyPhrase],
        passthrough: String? = nil
    ) {
        self.name = name
        self.phrases = phrases
        self.passthrough = passthrough
    }
}
