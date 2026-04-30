import Foundation

public struct SigningKeyResponse: Codable {
    public let data: SigningKey

    public init(
        data: SigningKey
    ) {
        self.data = data
    }
}
