import Foundation

public struct CreateStaticRenditionRequest: Codable {
    public let resolution: CreateStaticRenditionRequest_Resolution
    public let passthrough: String?

    public init(
        resolution: CreateStaticRenditionRequest_Resolution,
        passthrough: String? = nil
    ) {
        self.resolution = resolution
        self.passthrough = passthrough
    }
}
