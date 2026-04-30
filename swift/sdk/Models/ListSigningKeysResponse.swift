import Foundation

public struct ListSigningKeysResponse: Codable {
    public let data: [SigningKey]

    public init(
        data: [SigningKey]
    ) {
        self.data = data
    }
}
