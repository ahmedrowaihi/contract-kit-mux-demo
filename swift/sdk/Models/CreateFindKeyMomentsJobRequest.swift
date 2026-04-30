import Foundation

public struct CreateFindKeyMomentsJobRequest: Codable {
    public let passthrough: String?
    public let parameters: FindKeyMomentsJobParameters

    public init(
        passthrough: String? = nil,
        parameters: FindKeyMomentsJobParameters
    ) {
        self.passthrough = passthrough
        self.parameters = parameters
    }
}
