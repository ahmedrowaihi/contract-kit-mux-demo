import Foundation

public struct SourceMuxApiRequestShots: Codable {
    public let via: SourceMuxApiRequestShots_Via
    public let action: SourceMuxApiRequestShots_Action
    public let params: SourceMuxApiRequestShotsParams?

    public init(
        via: SourceMuxApiRequestShots_Via,
        action: SourceMuxApiRequestShots_Action,
        params: SourceMuxApiRequestShotsParams? = nil
    ) {
        self.via = via
        self.action = action
        self.params = params
    }
}
