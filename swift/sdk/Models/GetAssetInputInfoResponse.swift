import Foundation

public struct GetAssetInputInfoResponse: Codable {
    public let data: [InputInfo]

    public init(
        data: [InputInfo]
    ) {
        self.data = data
    }
}
