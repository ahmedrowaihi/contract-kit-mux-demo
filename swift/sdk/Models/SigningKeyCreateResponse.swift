import Foundation

public struct SigningKeyCreateResponse: Codable {
    public let data: Any

    public init(
        data: Any
    ) {
        self.data = data
    }
}
