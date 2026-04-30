import Foundation

public struct SigningKey: Codable {
    public let id: String
    public let createdAt: String
    public let privateKey: Data?

    public init(
        id: String,
        createdAt: String,
        privateKey: Data? = nil
    ) {
        self.id = id
        self.createdAt = createdAt
        self.privateKey = privateKey
    }

    enum CodingKeys: String, CodingKey {
        case id
        case createdAt = "created_at"
        case privateKey = "private_key"
    }
}
