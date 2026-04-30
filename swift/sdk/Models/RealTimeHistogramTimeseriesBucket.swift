import Foundation

public struct RealTimeHistogramTimeseriesBucket: Codable {
    public let start: Int64
    public let end: Int64

    public init(
        start: Int64,
        end: Int64
    ) {
        self.start = start
        self.end = end
    }
}
