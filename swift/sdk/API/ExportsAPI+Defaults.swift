import Foundation

public extension ExportsAPI {
    /// GET /data/v1/exports
    func listExports() async throws -> ListExportsResponse {
        return try await self.listExports(options: RequestOptions())
    }

    /// GET /data/v1/exports
    func listExportsWithResponse() async throws -> (ListExportsResponse, HTTPURLResponse) {
        return try await self.listExportsWithResponse(options: RequestOptions())
    }

    /// GET /data/v1/exports/views
    func listExportsViews() async throws -> ListVideoViewExportsResponse {
        return try await self.listExportsViews(options: RequestOptions())
    }

    /// GET /data/v1/exports/views
    func listExportsViewsWithResponse() async throws -> (ListVideoViewExportsResponse, HTTPURLResponse) {
        return try await self.listExportsViewsWithResponse(options: RequestOptions())
    }
}
