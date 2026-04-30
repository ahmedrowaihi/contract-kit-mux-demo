import Foundation

public struct WhoAmIResponse: Codable {
    public let data: WhoAmIResponse_Data

    public init(
        data: WhoAmIResponse_Data
    ) {
        self.data = data
    }
}
