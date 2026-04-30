import Foundation

public struct TranscriptionVocabularyResponse: Codable {
    public let data: TranscriptionVocabulary

    public init(
        data: TranscriptionVocabulary
    ) {
        self.data = data
    }
}
