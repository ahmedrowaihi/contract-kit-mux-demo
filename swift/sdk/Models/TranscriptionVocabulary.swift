import Foundation

public struct TranscriptionVocabulary: Codable {
    public let id: String
    public let name: String?
    public let phrases: [TranscriptionVocabularyPhrase]?
    public let passthrough: String?
    public let createdAt: String
    public let updatedAt: String

    public init(
        id: String,
        name: String? = nil,
        phrases: [TranscriptionVocabularyPhrase]? = nil,
        passthrough: String? = nil,
        createdAt: String,
        updatedAt: String
    ) {
        self.id = id
        self.name = name
        self.phrases = phrases
        self.passthrough = passthrough
        self.createdAt = createdAt
        self.updatedAt = updatedAt
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case phrases
        case passthrough
        case createdAt = "created_at"
        case updatedAt = "updated_at"
    }
}
