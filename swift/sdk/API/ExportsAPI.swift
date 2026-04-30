import Foundation

public protocol ExportsAPI {
    /// GET /data/v1/exports
    func listExports(
        options: RequestOptions
    ) async throws -> ListExportsResponse

    /// GET /data/v1/exports
    func listExportsWithResponse(
        options: RequestOptions
    ) async throws -> (ListExportsResponse, HTTPURLResponse)

    /// GET /data/v1/exports/views
    func listExportsViews(
        options: RequestOptions
    ) async throws -> ListVideoViewExportsResponse

    /// GET /data/v1/exports/views
    func listExportsViewsWithResponse(
        options: RequestOptions
    ) async throws -> (ListVideoViewExportsResponse, HTTPURLResponse)
}
