import Foundation

public struct CreateStaticRenditionResponse: Codable {
    public let data: StaticRendition

    public init(
        data: StaticRendition
    ) {
        self.data = data
    }
}
