import Foundation

public struct SourceMuxApiCreateTrack: Codable {
    public let via: SourceMuxApiCreateTrack_Via
    public let action: SourceMuxApiCreateTrack_Action
    public let params: SourceMuxApiCreateTrackParams

    public init(
        via: SourceMuxApiCreateTrack_Via,
        action: SourceMuxApiCreateTrack_Action,
        params: SourceMuxApiCreateTrackParams
    ) {
        self.via = via
        self.action = action
        self.params = params
    }
}
