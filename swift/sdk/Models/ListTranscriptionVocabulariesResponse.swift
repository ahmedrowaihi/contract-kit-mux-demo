import Foundation

public struct ListTranscriptionVocabulariesResponse: Codable {
    public let data: [TranscriptionVocabulary]?

    public init(
        data: [TranscriptionVocabulary]? = nil
    ) {
        self.data = data
    }
}
