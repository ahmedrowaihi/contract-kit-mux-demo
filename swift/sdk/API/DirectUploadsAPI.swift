import Foundation

public protocol DirectUploadsAPI {
    /// GET /video/v1/uploads
    func listDirectUploads(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> ListUploadsResponse

    /// GET /video/v1/uploads
    func listDirectUploadsWithResponse(
        limit: Int32?,
        page: Int32?,
        options: RequestOptions
    ) async throws -> (ListUploadsResponse, HTTPURLResponse)

    /// POST /video/v1/uploads
    func createDirectUpload(
        body: CreateUploadRequest,
        options: RequestOptions
    ) async throws -> UploadResponse

    /// POST /video/v1/uploads
    func createDirectUploadWithResponse(
        body: CreateUploadRequest,
        options: RequestOptions
    ) async throws -> (UploadResponse, HTTPURLResponse)

    /// GET /video/v1/uploads/{UPLOAD_ID}
    func getDirectUpload(
        UPLOADID: String,
        options: RequestOptions
    ) async throws -> UploadResponse

    /// GET /video/v1/uploads/{UPLOAD_ID}
    func getDirectUploadWithResponse(
        UPLOADID: String,
        options: RequestOptions
    ) async throws -> (UploadResponse, HTTPURLResponse)

    /// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
    func cancelDirectUpload(
        UPLOADID: String,
        options: RequestOptions
    ) async throws -> UploadResponse

    /// PUT /video/v1/uploads/{UPLOAD_ID}/cancel
    func cancelDirectUploadWithResponse(
        UPLOADID: String,
        options: RequestOptions
    ) async throws -> (UploadResponse, HTTPURLResponse)
}
