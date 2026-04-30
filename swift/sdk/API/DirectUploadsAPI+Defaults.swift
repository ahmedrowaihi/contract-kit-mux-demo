import Foundation

public extension DirectUploadsAPI {
    /// GET /video/v1/uploads
    func listDirectUploads(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> ListUploadsResponse {
        return try await self.listDirectUploads(limit: limit, page: page, options: RequestOptions())
    }

    /// GET /video/v1/uploads
    func listDirectUploadsWithResponse(
        limit: Int32? = nil,
        page: Int32? = nil
    ) async throws -> (ListUploadsResponse, HTTPURLResponse) {
        return try await self.listDirectUploadsWithResponse(limit: limit, page: page, options: RequestOptions())
    }

    /// POST /video/v1/uploads
    func createDirectUpload(
        body: CreateUploadRequest
    ) async throws -> UploadResponse {
        return try await self.createDirectUpload(body: body, options: RequestOptions())
    }

    /// POST /video/v1/uploads
    func createDirectUploadWithResponse(
        body: CreateUploadRequest
    ) async throws -> (UploadResponse, HTTPURLResponse) {
        return try await self.createDirectUploadWithResponse(body: body, options: RequestOptions())
    }

    /// GET /video/v1/uploads/{UPLOAD_ID}
    func getDirectUpload(
        UPLOADID: String
    ) async throws -> UploadResponse {
        return try await self.getDirectUpload(UPLOADID: UPLOADID, options: RequestOptions())
    }

    /// GET /video/v1/uploads/{UPLOAD_ID}
    func getDirectUploadWithResponse(
        UPLOADID: String
    ) async throws -> (UploadResponse, HTTPURLResponse) {
        return try await self.getDirectUploadWithResponse(UPLOADID: UPLOADID, options: RequestOptions())
    }

    /// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
    func cancelDirectUpload(
        UPLOADID: String
    ) async throws -> UploadResponse {
        return try await self.cancelDirectUpload(UPLOADID: UPLOADID, options: RequestOptions())
    }

    /// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
    func cancelDirectUploadWithResponse(
        UPLOADID: String
    ) async throws -> (UploadResponse, HTTPURLResponse) {
        return try await self.cancelDirectUploadWithResponse(UPLOADID: UPLOADID, options: RequestOptions())
    }
}
