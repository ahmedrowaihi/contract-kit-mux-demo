import Foundation

public struct Error: Codable {
    public let id: Int64
    public let percentage: Double
    public let notes: String
    public let message: String
    public let lastSeen: String
    public let description: String
    public let count: Int64
    public let code: Int64
    public let playerErrorCode: String

    public init(
        id: Int64,
        percentage: Double,
        notes: String,
        message: String,
        lastSeen: String,
        description: String,
        count: Int64,
        code: Int64,
        playerErrorCode: String
    ) {
        self.id = id
        self.percentage = percentage
        self.notes = notes
        self.message = message
        self.lastSeen = lastSeen
        self.description = description
        self.count = count
        self.code = code
        self.playerErrorCode = playerErrorCode
    }

    enum CodingKeys: String, CodingKey {
        case id
        case percentage
        case notes
        case message
        case lastSeen = "last_seen"
        case description
        case count
        case code
        case playerErrorCode = "player_error_code"
    }
}
